import type { StreamSession } from "./stream-session";

export interface Env {
  STREAM_SESSION: DurableObjectNamespace<StreamSession>;
  API_ID: string;
  API_HASH: string;
  BOT_TOKEN: string;
  OWNER_ID?: string;
  BIN_CHANNEL: string;
  WEBHOOK_SECRET: string;
  PUBLIC_URL: string;
  HASH_LENGTH?: string;
  UPLOAD_TOKEN?: string;
}
