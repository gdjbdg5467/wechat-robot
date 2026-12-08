import { DurableObject } from "cloudflare:workers";
import { Api, TelegramClient, utils } from "teleproto";
import { StringSession } from "teleproto/sessions";
import type { Env } from "./types";
import {
  channelEntity,
  clampHashLength,
  deserializeLocation,
  extractWebhookMedia,
  FileMeta,
  isFileReferenceError,
  json,
  makeHash,
  parseRange,
  parseStreamPath,
  safeFileName,
  serializeLocation,
} from "./file-meta";

const CHUNK_SIZE = 512 * 1024;

export class StreamSession extends DurableObject<Env> {
  private client: TelegramClient | null = null;
  private initPromise: Promise<void> | null = null;

  constructor(ctx: DurableObjectState, env: Env) {
    super(ctx, env);
  }

  private get hashLength(): number {
    return clampHashLength(this.env.HASH_LENGTH);
  }

  private get publicUrl(): string {
    return (this.env.PUBLIC_URL ?? "").replace(/\/+$/, "");
  }

  private async ensureClient(): Promise<TelegramClient> {
    if (this.client) return this.client;
    this.initPromise ??= this.initializeClient().finally(() => {
      this.initPromise = null;
    });
    await this.initPromise;
    if (!this.client) throw new Error("Telegram client initialization failed");
    return this.client;
  }

  private async initializeClient(): Promise<void> {
    const saved = await this.ctx.storage.get<string>("session");
    const client = new TelegramClient(
      new StringSession(saved ?? ""),
      Number(this.env.API_ID),
      this.env.API_HASH,
      { connectionRetries: 3, requestRetries: 3 }
    );
    await client.connect();
    if (!(await client.isUserAuthorized())) {
      await client.start({ botAuthToken: this.env.BOT_TOKEN });
    }
    await this.ctx.storage.put(
      "session",
      (client.session as StringSession).save()
    );
    this.client = client;
  }

  async health(): Promise<Response> {
    try {
      await this.ensureClient();
      return json({ status: "ok", telegram: "connected" });
    } catch (error) {
      return json(
        { status: "error", error: error instanceof Error ? error.message : String(error) },
        500
      );
    }
  }

  async inspectMessage(messageId: number): Promise<Response> {
    try {
      const client = await this.ensureClient();
      const result = await client.invoke(
        new Api.channels.GetMessages({
          channel: channelEntity(this.env.BIN_CHANNEL),
          id: [new Api.InputMessageID({ id: messageId })],
        })
      );
      const messages = "messages" in result ? result.messages : [];
      const message = messages[0] as { id?: number; media?: unknown } | undefined;
      return json({
        ok: true,
        channel: this.env.BIN_CHANNEL,
        id: message?.id ?? null,
        hasMedia: Boolean(message?.media),
      });
    } catch (error) {
      return json(
        {
          ok: false,
          error: error instanceof Error ? error.message : String(error),
        },
        500
      );
    }
  }

  async lastLink(): Promise<Response> {
    const link = await this.ctx.storage.get<string>("lastLink");
    const meta = await this.ctx.storage.get<FileMeta>("lastMeta");
    return json({ link: link ?? null, meta: meta ?? null });
  }

  async handleUpdate(update: unknown): Promise<void> {
    const payload = update as {
      message?: {
        message_id: number;
        chat?: { id: number };
        from?: { id: number };
        text?: string;
      };
    };
    const message = payload?.message;
    if (!message?.chat) return;
    if (
      this.env.OWNER_ID &&
      String(message.from?.id ?? "") !== this.env.OWNER_ID
    ) {
      return;
    }

    const client = await this.ensureClient();
    if (typeof message.text === "string" && message.text.startsWith("/start")) {
      await client.sendMessage(message.chat.id, {
        message: "转发任意文件给我，我会返回一个可播放/可下载的直链。",
      });
      return;
    }

    if (!extractWebhookMedia(message)) return;

    const forwarded = await client.forwardMessages(
      channelEntity(this.env.BIN_CHANNEL),
      {
        messages: message.message_id,
        fromPeer: message.chat.id,
      }
    );
    const stored = forwarded[0];
    if (!stored?.media) return;

    const meta = await this.buildMeta(stored.id, stored.media);
    const link = `${this.publicUrl}/${meta.hash}${stored.id}`;
    await this.ctx.storage.put(`file:${stored.id}`, meta);
    await this.ctx.storage.put("lastLink", link);
    await this.ctx.storage.put("lastMeta", meta);
    await client.sendMessage(message.chat.id, { message: link });
  }

  /** 接收外部上传的文件字节，存入归档频道并返回直链。 */
  async uploadAndLink(
    data: Uint8Array,
    fileName: string,
    mime: string
  ): Promise<Response> {
    try {
      const client = await this.ensureClient();
      const buffer = Buffer.from(data);
      // teleproto 从 Buffer 的 .name 属性读取文件名
      (buffer as any).name = fileName || "file.bin";
      const isImage = mime.startsWith("image/");
      const isVideo = mime.startsWith("video/");
      const sent = await client.sendFile(channelEntity(this.env.BIN_CHANNEL), {
        file: buffer,
        forceDocument: !isImage && !isVideo,
        fileSize: buffer.length,
        supportsStreaming: isVideo,
      });
      const media = (sent as any)?.media;
      if (!media) {
        return json({ ok: false, error: "上传后未获取到媒体" }, 500);
      }
      const meta = await this.buildMeta(sent.id, media);
      // 覆盖由文件名推断出的 mime/name，使用调用方提供的准确值
      meta.mime = mime || meta.mime;
      meta.name = fileName || meta.name;
      const link = `${this.publicUrl}/${meta.hash}${sent.id}`;
      await this.ctx.storage.put(`file:${sent.id}`, meta);
      await this.ctx.storage.put("lastLink", link);
      await this.ctx.storage.put("lastMeta", meta);
      return json({
        ok: true,
        link,
        messageId: sent.id,
        name: meta.name,
        size: meta.size,
        mime: meta.mime,
      });
    } catch (error) {
      return json(
        {
          ok: false,
          error: error instanceof Error ? error.message : String(error),
        },
        500
      );
    }
  }

  private async buildMeta(messageId: number, media: any): Promise<FileMeta> {
    const info = utils.getFileInfo(media);
    const location = info.location as any;
    const id = location.id?.toString() ?? "0";
    const accessHash = location.accessHash?.toString() ?? "0";
    const hash = await makeHash(id, accessHash, this.hashLength);
    const document = media?.document ?? media?.photo;
    const attributes = document?.attributes ?? [];
    const filenameAttr = attributes.find(
      (attribute: any) => attribute.className === "DocumentAttributeFilename"
    );
    const mime =
      document?.mimeType && typeof document.mimeType === "string"
        ? document.mimeType
        : "image/jpeg";
    const name =
      filenameAttr?.fileName && typeof filenameAttr.fileName === "string"
        ? filenameAttr.fileName
        : `photo_${messageId}.jpg`;
    const size =
      info.size?.toJSNumber?.() ??
      document?.size?.toJSNumber?.() ??
      Number(document?.size ?? 0);

    return {
      messageId,
      hash,
      size,
      mime,
      name,
      dcId: info.dcId ?? 0,
      location: serializeLocation(location),
    };
  }

  private async refreshMeta(messageId: number): Promise<FileMeta | null> {
    const client = await this.ensureClient();
    const messages = await client.getMessages(
      channelEntity(this.env.BIN_CHANNEL),
      { ids: [messageId] }
    );
    const message = messages[0];
    if (!message?.media) return null;
    const meta = await this.buildMeta(messageId, message.media);
    await this.ctx.storage.put(`file:${messageId}`, meta);
    return meta;
  }

  async stream(request: Request): Promise<Response> {
    const url = new URL(request.url);
    const target = parseStreamPath(
      url.pathname,
      url.searchParams.get("hash"),
      this.hashLength
    );
    if (!target || !Number.isSafeInteger(target.messageId)) {
      return json({ error: "invalid path" }, 400);
    }

    const meta = await this.ctx.storage.get<FileMeta>(`file:${target.messageId}`);
    if (!meta) return json({ error: "file not found" }, 404);
    if (meta.hash !== target.hash) return json({ error: "invalid hash" }, 403);
    if (meta.size <= 0) return json({ error: "unknown file size" }, 409);

    const range = parseRange(request.headers.get("Range"), meta.size);
    if (!range) {
      return new Response("416: Range not satisfiable", {
        status: 416,
        headers: { "Content-Range": `bytes */${meta.size}` },
      });
    }

    await this.ensureClient();
    const disposition =
      meta.mime.startsWith("video/") ||
      meta.mime.startsWith("audio/") ||
      meta.mime.startsWith("image/")
        ? "inline"
        : "attachment";
    const headers = new Headers({
      "Content-Type": meta.mime,
      "Content-Length": String(range.until - range.from + 1),
      "Accept-Ranges": "bytes",
      "Content-Range": `bytes ${range.from}-${range.until}/${meta.size}`,
      "Content-Disposition": `${disposition}; filename="${safeFileName(meta.name)}"`,
      "Cache-Control": "public, max-age=3600",
    });

    return new Response(
      this.createBody(meta, range.from, range.until),
      { status: request.headers.has("Range") ? 206 : 200, headers }
    );
  }

  private createBody(
    initialMeta: FileMeta,
    from: number,
    until: number
  ): ReadableStream<Uint8Array> {
    let meta = initialMeta;
    let location = deserializeLocation(meta.location) as any;
    const aligned = Math.floor(from / CHUNK_SIZE) * CHUNK_SIZE;
    const byteLimit = until + 1 - aligned;
    let position = aligned;
    let iterator: AsyncIterator<Uint8Array> | undefined;
    let refreshed = false;

    const client = this.client!;

    return new ReadableStream<Uint8Array>({
      pull: async (controller) => {
        try {
          if (!iterator) {
            iterator = client
              .iterDownload(location, {
                offset: aligned,
                limit: byteLimit,
                requestSize: CHUNK_SIZE,
                dcId: meta.dcId,
              })
              [Symbol.asyncIterator]();
          }
          const result = await iterator.next();
          if (result.done) {
            controller.close();
            return;
          }
          const chunk = result.value;
          const chunkStart = position;
          const chunkEnd = position + chunk.length - 1;
          const start = Math.max(from, chunkStart);
          const end = Math.min(until, chunkEnd);
          position += chunk.length;
          if (end >= start) {
            controller.enqueue(
              chunk.subarray(start - chunkStart, end - chunkStart + 1)
            );
          }
        } catch (error) {
          if (!refreshed && isFileReferenceError(error)) {
            refreshed = true;
            const fresh = await this.refreshMeta(meta.messageId);
            if (fresh) {
              meta = fresh;
              location = deserializeLocation(fresh.location);
              position = aligned;
              iterator = undefined;
              return;
            }
          }
          controller.error(error);
        }
      },
      cancel: () => {
        void iterator?.return?.();
      },
    });
  }
}
