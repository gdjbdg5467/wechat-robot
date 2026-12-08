const publicUrl = process.argv[2] ?? process.env.PUBLIC_URL;
const botToken = process.env.BOT_TOKEN;
const secret = process.env.WEBHOOK_SECRET;

if (!publicUrl || !botToken || !secret) {
  console.error(
    "Usage: BOT_TOKEN=... WEBHOOK_SECRET=... node scripts/set-webhook.mjs <PUBLIC_URL>"
  );
  process.exit(1);
}

const url = `${publicUrl.replace(/\/+$/, "")}/telegram/webhook`;
const response = await fetch(
  `https://api.telegram.org/bot${botToken}/setWebhook`,
  {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({
      url,
      secret_token: secret,
      allowed_updates: ["message"],
    }),
  }
);
console.log(await response.text());
