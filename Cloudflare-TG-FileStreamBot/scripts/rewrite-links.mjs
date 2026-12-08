import { Api, TelegramClient } from "teleproto";
import { StringSession } from "teleproto/sessions";

const apiId = Number(process.env.API_ID);
const apiHash = process.env.API_HASH;
const botToken = process.env.BOT_TOKEN;
const ownerId = Number(process.env.OWNER_ID);
const oldDomains = (
  process.env.OLD_DOMAINS ??
  "https://your-worker.workers.dev,http://127.0.0.1:8787"
)
  .split(",")
  .map((domain) => domain.trim())
  .filter(Boolean);
const newDomain = (process.env.NEW_DOMAIN ?? "https://example.com").replace(
  /\/+$/,
  ""
);

if (!apiId || !apiHash || !botToken || !ownerId) {
  console.error("API_ID / API_HASH / BOT_TOKEN / OWNER_ID are required");
  process.exit(1);
}

const client = new TelegramClient(new StringSession(""), apiId, apiHash, {
  connectionRetries: 3,
  requestRetries: 3,
});

try {
  await client.connect();
  await client.start({ botAuthToken: botToken });

  const collected = [];
  for (let start = 1; start <= 400; start += 100) {
    const ids = [];
    for (let id = start; id < start + 100; id += 1) {
      ids.push(new Api.InputMessageID({ id }));
    }
    const result = await client.invoke(
      new Api.messages.GetMessages({ id: ids })
    );
    for (const message of result.messages ?? []) {
      if (
        message.out &&
        typeof message.message === "string" &&
        oldDomains.some((domain) => message.message.includes(domain))
      ) {
        collected.push(message);
      }
    }
  }

  let edited = 0;

  for (const message of collected) {
    const text = message.message;
    if (
      !text ||
      !message.out ||
      !oldDomains.some((domain) => text.includes(domain))
    ) {
      continue;
    }

    let newText = text;
    for (const domain of oldDomains) {
      newText = newText.split(domain).join(newDomain);
    }
    const response = await fetch(
      `https://api.telegram.org/bot${botToken}/editMessageText`,
      {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({
          chat_id: ownerId,
          message_id: message.id,
          text: newText,
        }),
      }
    );
    const result = await response.json();
    if (result.ok) {
      edited += 1;
      console.log(`edited ${message.id}: ${newText}`);
    } else {
      console.error(`failed ${message.id}: ${result.description}`);
    }
  }

  console.log(`done, edited ${edited} message(s)`);
} finally {
  await client.disconnect();
}
