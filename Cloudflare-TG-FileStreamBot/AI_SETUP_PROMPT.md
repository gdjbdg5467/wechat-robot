# AI 搭建提示词：Cloudflare-TG-FileStreamBot

> 把下面 `---` 之间的整段内容复制给具备「文件读写 + 终端 + 网络」能力的 AI 助手。
> 方括号 `<...>` 里是需要你替换的参数。不要填真实密钥到公开位置。

---

你是 Cloudflare Workers 部署助手。请把 GitHub 仓库 `https://github.com/gdjbdg5467/Cloudflare-TG-FileStreamBot` 部署到我的 Cloudflare 账号，并完成 Telegram webhook、自定义域名和端到端验证。

## 一、我会提供的参数

| 参数 | 说明 | 示例 |
| --- | --- | --- |
| `<CF_API_TOKEN>` | Cloudflare User API Token，需要 Workers 编辑权限 | `cfut_...` |
| `<API_ID>` | Telegram API ID | `21503033` |
| `<API_HASH>` | Telegram API Hash | 32 位十六进制 |
| `<BOT_TOKEN>` | BotFather 给的 token | `123456:ABC...` |
| `<OWNER_ID>` | 允许使用的用户数字 ID | `6600692426` |
| `<BIN_CHANNEL>` | 归档频道 ID | `-1001234567890` |
| `<DOMAIN>` | 可选，自定义域名；不填则先用 workers.dev | `example.com` |

如果任何参数缺失，先问我，不要猜测、不要编造。

## 二、硬性约束

- 只使用 **Cloudflare Workers + Durable Objects**，禁止使用 Containers、Pages Functions、Python 或自建服务器。
- 绝不打印、回显或提交任何令牌 / secret / `.dev.vars` 内容。
- 所有凭据只能写入本地 `.dev.vars`，并确保 `.gitignore` 包含 `.dev.vars`、`.cf-token`、`.gh-token`、`.wrangler/`、`node_modules/`。
- Wrangler 使用 4.x；配置必须包含 `nodejs_compat`、`compatibility_date >= 2026-12-04`。
- Durable Object 迁移必须是 `new_sqlite_classes`，不能用 `new_classes`（免费账号会报 10097）。
- 任何命令失败立即停止，报告失败命令和错误，不要自行跳过。

## 三、执行步骤

### 1. 验证 Cloudflare 令牌

把令牌写入本地忽略文件（不要打印）：

```bash
printf '%s' '<CF_API_TOKEN>' > .cf-token
export CLOUDFLARE_API_TOKEN="$(tr -d '\r\n' < .cf-token)"
npx wrangler whoami
```

确认输出的账号是你期望的账号。

### 2. 拉取代码并安装依赖

```bash
git clone https://github.com/gdjbdg5467/Cloudflare-TG-FileStreamBot.git
cd Cloudflare-TG-FileStreamBot
npm install
npm run typecheck
```

### 3. 生成 webhook secret

```bash
node -e "console.log(require('crypto').randomBytes(24).toString('hex'))"
```

把结果记为 `<WEBHOOK_SECRET>`，不要告诉我之外的人。

### 4. 本地配置（仅用于写入远端 secrets）

```bash
cat > .dev.vars <<'EOF'
API_ID=<API_ID>
API_HASH=<API_HASH>
BOT_TOKEN=<BOT_TOKEN>
OWNER_ID=<OWNER_ID>
BIN_CHANNEL=<BIN_CHANNEL>
WEBHOOK_SECRET=<WEBHOOK_SECRET>
PUBLIC_URL=http://127.0.0.1:8787
EOF
```

确认 `.dev.vars` 已在 `.gitignore` 中。

### 5. 首次部署，拿到 workers.dev 地址

```bash
npx wrangler deploy
```

记录输出中的 Worker URL，例如 `https://xxx.workers.dev`。

### 6. 写入远端 secrets

根据是否提供 `<DOMAIN>` 决定 `PUBLIC_URL`：

- 提供了 `<DOMAIN>`：`PUBLIC_URL=https://<DOMAIN>`
- 没提供：`PUBLIC_URL=<上一步的 workers.dev URL>`

逐个写入（不要打印值）：

```bash
set -a; source ./.dev.vars; set +a
export PUBLIC_URL="<最终域名>"
for key in API_ID API_HASH BOT_TOKEN OWNER_ID BIN_CHANNEL WEBHOOK_SECRET PUBLIC_URL; do
  printf '%s' "${!key}" | npx wrangler secret put "$key"
done
```

### 7. 注册 Telegram webhook

```bash
node scripts/set-webhook.mjs "$PUBLIC_URL"
```

应返回 `{"ok":true,"result":true}`。

### 8. 健康检查

```bash
curl -sS "$PUBLIC_URL/health"
```

应返回 `{"status":"ok","telegram":"connected"}`。如果不是，检查 bot 是否登录成功、`BIN_CHANNEL` 格式是否正确。

### 9. 如果使用自定义域名

1. 在 Cloudflare 控制台把 `<DOMAIN>` 绑定到该 Worker，并确认 `https://<DOMAIN>/health` 正常。
2. 更新 `PUBLIC_URL` secret 并重新注册 webhook：

   ```bash
   printf '%s' "https://<DOMAIN>" | npx wrangler secret put PUBLIC_URL
   node scripts/set-webhook.mjs "https://<DOMAIN>"
   ```

3. **必须**强制 Durable Object 立即加载新配置，否则活跃实例可能继续用旧域名：

   ```bash
   npx wrangler deploy --durable-objects-code-update-mode immediate
   ```

4. 如需关闭 workers.dev 入口：

   ```bash
   npm run deploy:prod
   ```

### 10. 端到端验证

优先让用户给 bot 发一个真实文件，确认 bot 回复直链。若用户暂时没法发，用 bot 给 `<OWNER_ID>` 发一个小文件，然后模拟 webhook：

```bash
# 用 Bot API 发文件，记下返回的 message_id
curl -F chat_id=<OWNER_ID> -F document=@test.txt \
  "https://api.telegram.org/bot<BOT_TOKEN>/sendDocument"
```

```bash
curl -X POST "$PUBLIC_URL/telegram/webhook" \
  -H "Content-Type: application/json" \
  -H "X-Telegram-Bot-Api-Secret-Token: <WEBHOOK_SECRET>" \
  -d '{"message":{"message_id":<上一步的message_id>,"chat":{"id":<OWNER_ID>},"from":{"id":<OWNER_ID>},"document":{"file_name":"test.txt"}}}'
```

```bash
curl -sS -H "X-Debug-Secret: <WEBHOOK_SECRET>" "$PUBLIC_URL/debug/last"
```

拿到 `link` 后：

- 完整下载应与原文件字节一致；
- 带 `Range: bytes=0-10` 请求应返回 `206 Partial Content`。

## 四、故障排查

- `10097 / new_sqlite_classes`：确认 `wrangler.jsonc` 的 migrations 用 `new_sqlite_classes`。
- 部署成功但 `/health` 失败：确认 secrets 已写入，且 `BIN_CHANNEL` 是 `-100...` 格式、bot 是频道管理员。
- 改了 `PUBLIC_URL` 但直链还是旧域名：Cloudflare 默认延迟更新 Durable Objects，执行 `--durable-objects-code-update-mode immediate` 重新部署。
- `BOT_METHOD_INVALID / messages.GetHistory`：bot 不能调用该 API，项目已改用 `channels.GetMessages + InputMessageID`，不要改回旧写法。
- 免费额度告警：Durable Objects 长连接会计 duration，高频使用建议 Workers Paid。

## 五、最终汇报

请按下面格式汇报，不要泄露任何 secret：

```
部署状态：成功 / 失败
Worker URL：
自定义域名：
Webhook 地址：
已写入 secrets：API_ID / API_HASH / BOT_TOKEN / OWNER_ID / BIN_CHANNEL / WEBHOOK_SECRET / PUBLIC_URL
health：通过 / 未通过
端到端：完整下载一致 / Range 206 正常 / 未测
备注：
```

---

## 附：最短版（适合直接粘贴）

```text
把 https://github.com/gdjbdg5467/Cloudflare-TG-FileStreamBot 部署到 Cloudflare Workers。
参数：CF_API_TOKEN=<...>，API_ID=<...>，API_HASH=<...>，BOT_TOKEN=<...>，OWNER_ID=<...>，BIN_CHANNEL=<...>，DOMAIN=<...或留空>。
要求：只用 Workers + Durable Objects；不要打印任何密钥；凭据写 .dev.vars 并 gitignore；DO 迁移用 new_sqlite_classes。
步骤：验证令牌 → 克隆并安装 → typecheck → 生成 WEBHOOK_SECRET → 首次 wrangler deploy 拿 URL → 写入 7 个 secrets → set-webhook → /health 验证 → 若用自定义域名则更新 PUBLIC_URL 并用 --durable-objects-code-update-mode immediate 重新部署 → 发测试文件并验证直链完整下载与 Range 206。
最后按格式汇报部署状态、URL、域名、webhook、验证结果，不要泄露密钥。
```
