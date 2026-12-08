import { Api } from "teleproto";
import bigInt from "big-integer";

export type StoredLocation = {
  className: string;
  id?: string;
  accessHash?: string;
  fileReference?: string;
  thumbSize?: string;
  volumeId?: string;
  localId?: number;
  big?: boolean;
};

export type FileMeta = {
  messageId: number;
  hash: string;
  size: number;
  mime: string;
  name: string;
  dcId: number;
  location: StoredLocation;
};

export function json(data: unknown, status = 200): Response {
  return new Response(JSON.stringify(data), {
    status,
    headers: { "Content-Type": "application/json; charset=utf-8" },
  });
}

export function clampHashLength(raw: string | undefined): number {
  const value = Number(raw ?? 8);
  if (!Number.isFinite(value)) return 8;
  return Math.min(64, Math.max(5, Math.floor(value)));
}

export async function makeHash(
  id: string,
  accessHash: string,
  length: number
): Promise<string> {
  const input = new TextEncoder().encode(`${id}:${accessHash}`);
  const digest = await crypto.subtle.digest("SHA-256", input);
  return Array.from(new Uint8Array(digest))
    .map((b) => b.toString(16).padStart(2, "0"))
    .join("")
    .slice(0, length);
}

export function serializeLocation(location: any): StoredLocation {
  return {
    className: location.className,
    id: location.id != null ? location.id.toString() : undefined,
    accessHash:
      location.accessHash != null ? location.accessHash.toString() : undefined,
    fileReference: location.fileReference
      ? Buffer.from(location.fileReference).toString("base64")
      : undefined,
    thumbSize: location.thumbSize ?? undefined,
    volumeId:
      location.volumeId != null ? location.volumeId.toString() : undefined,
    localId: location.localId ?? undefined,
    big: location.big ?? undefined,
  };
}

export function deserializeLocation(stored: StoredLocation): any {
  const Ctor = (Api as any)[stored.className];
  if (!Ctor) throw new Error(`Unknown TL location class: ${stored.className}`);
  return new Ctor({
    id: stored.id ? bigInt(stored.id) : undefined,
    accessHash: stored.accessHash ? bigInt(stored.accessHash) : undefined,
    fileReference: stored.fileReference
      ? Buffer.from(stored.fileReference, "base64")
      : undefined,
    thumbSize: stored.thumbSize ?? "",
    volumeId: stored.volumeId ? bigInt(stored.volumeId) : undefined,
    localId: stored.localId,
    big: stored.big,
  });
}

export function channelEntity(raw: string): any {
  const value = raw.trim();
  if (/^-\d+$/.test(value)) {
    const channelId = bigInt(value).add("1000000000000").negate();
    return new Api.PeerChannel({ channelId });
  }
  if (/^\d+$/.test(value)) {
    return new Api.PeerChannel({ channelId: bigInt(value) });
  }
  return value;
}

export function extractWebhookMedia(message: any): any {
  if (!message) return null;
  const media =
    message.document ??
    message.video ??
    message.audio ??
    message.animation ??
    message.voice ??
    message.video_note;
  if (media) return media;
  if (Array.isArray(message.photo) && message.photo.length > 0) {
    return message.photo[message.photo.length - 1];
  }
  return null;
}

export function parseStreamPath(
  pathname: string,
  queryHash: string | null,
  hashLength: number
): { messageId: number; hash: string } | null {
  const path = decodeURIComponent(pathname.replace(/^\//, ""));
  const direct = new RegExp(`^([0-9a-f]{${hashLength}})(\\d+)$`).exec(path);
  if (direct) {
    return { hash: direct[1], messageId: Number(direct[2]) };
  }
  const legacy = /^(\d+)(?:\/.*)?$/.exec(path);
  if (legacy && queryHash) {
    return { hash: queryHash, messageId: Number(legacy[1]) };
  }
  return null;
}

export function parseRange(
  header: string | null,
  size: number
): { from: number; until: number } | null {
  let from = 0;
  let until = size - 1;
  if (header) {
    const match = /^bytes=(\d*)-(\d*)$/.exec(header.trim());
    if (!match || (match[1] === "" && match[2] === "")) return null;
    if (match[1] === "") {
      from = Math.max(0, size - Number(match[2]));
    } else {
      from = Number(match[1]);
      until = match[2] === "" ? size - 1 : Number(match[2]);
    }
  }
  if (
    !Number.isFinite(from) ||
    !Number.isFinite(until) ||
    from < 0 ||
    until >= size ||
    from > until
  ) {
    return null;
  }
  return { from, until };
}

export function isFileReferenceError(error: unknown): boolean {
  const message =
    error instanceof Error
      ? error.message
      : typeof error === "string"
        ? error
        : String((error as { errorMessage?: string })?.errorMessage ?? "");
  return message.includes("FILE_REFERENCE_EXPIRED");
}

export function safeFileName(name: string): string {
  return name.replace(/["\r\n]/g, "_");
}
