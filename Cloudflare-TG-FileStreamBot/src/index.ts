import { json } from "./file-meta";
import { StreamSession } from "./stream-session";
import type { Env } from "./types";

export { StreamSession };

export default {
  async fetch(request: Request, env: Env): Promise<Response> {
    const url = new URL(request.url);

    if (url.hostname.endsWith(".workers.dev")) {
      const redirectBase = (env.PUBLIC_URL ?? "https://example.com").replace(
        /\/+$/,
        ""
      );
      return Response.redirect(
        new URL(url.pathname + url.search, redirectBase).toString(),
        301
      );
    }

    const stub = env.STREAM_SESSION.get(
      env.STREAM_SESSION.idFromName("singleton")
    );

    if (url.pathname === "/telegram/webhook" && request.method === "POST") {
      if (
        request.headers.get("X-Telegram-Bot-Api-Secret-Token") !==
        env.WEBHOOK_SECRET
      ) {
        return json({ error: "forbidden" }, 403);
      }
      let update: unknown;
      try {
        update = await request.json();
      } catch {
        return json({ error: "invalid json" }, 400);
      }
      try {
        await stub.handleUpdate(update);
        return json({ ok: true });
      } catch (error) {
        return json(
          {
            error:
              error instanceof Error ? error.message : "webhook handler failed",
          },
          500
        );
      }
    }

    if (url.pathname === "/api/upload" && request.method === "POST") {
      const token =
        request.headers.get("X-Upload-Token") ??
        url.searchParams.get("token") ??
        "";
      const expected = env.UPLOAD_TOKEN || env.WEBHOOK_SECRET;
      if (!expected || token !== expected) {
        return json({ error: "forbidden" }, 403);
      }
      let data: Uint8Array;
      let fileName: string;
      let mime: string;
      const contentType = request.headers.get("Content-Type") ?? "";
      if (contentType.includes("multipart/form-data")) {
        const form = await request.formData();
        const file = form.get("file");
        if (!file || typeof file === "string") {
          return json({ error: "missing file" }, 400);
        }
        fileName = file.name || "file.bin";
        mime = file.type || "application/octet-stream";
        data = new Uint8Array(await file.arrayBuffer());
      } else {
        data = new Uint8Array(await request.arrayBuffer());
        fileName =
          url.searchParams.get("filename") ||
          url.searchParams.get("name") ||
          "file.bin";
        mime =
          contentType.split(";")[0].trim() || "application/octet-stream";
      }
      if (!data || data.byteLength === 0) {
        return json({ error: "empty file" }, 400);
      }
      // Telegram 单文件上传上限约 2GB，这里保守限制 2GB
      if (data.byteLength > 2 * 1024 * 1024 * 1024) {
        return json({ error: "file too large" }, 413);
      }
      return stub.uploadAndLink(data, fileName, mime);
    }

    if (url.pathname === "/health") {
      return stub.health();
    }

    if (
      url.pathname === "/debug/message" ||
      url.pathname === "/debug/last"
    ) {
      if (request.headers.get("X-Debug-Secret") !== env.WEBHOOK_SECRET) {
        return json({ error: "forbidden" }, 403);
      }
      if (url.pathname === "/debug/message") {
        const id = Number(url.searchParams.get("id"));
        if (!Number.isSafeInteger(id)) {
          return json({ error: "invalid id" }, 400);
        }
        return stub.inspectMessage(id);
      }
      return stub.lastLink();
    }

    if (url.pathname === "/") {
      return json({
        server_status: "running",
        bot: "telegram-filestreamer-workers",
        endpoints: [
          "/telegram/webhook",
          "/api/upload",
          "/health",
          "/{hash}{messageId}",
        ],
      });
    }

    return stub.stream(request);
  },
} satisfies ExportedHandler<Env>;
