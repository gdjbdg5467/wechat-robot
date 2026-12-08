# Cloudflare-TG-FileStreamBot

把 Telegram 文件转成可播放 / 可下载的直链。这是 `rong6/TG-FileStreamBot` 的 **Workers-only** 重写版：不跑 Python、不用 Containers，只用 Cloudflare Workers + Durable Objects。

[![Deploy to Cloudflare Workers](https://deploy.workers.cloudflare.com/button)](https://deploy.workers.cloudflare.com/?url=https://github.com/gdjbdg5467/Cloudflare-TG-FileStreamBot)

一键部署链接（可手动复制）：

```
https://deploy.workers.cloudflare.com/?url=https://github.com/gdjbdg5467/Cloudflare-TG-FileStreamBot
```

## AI 搭建提示词

如果你希望让另一个 AI 助手自动完成整套搭建，把下面这段发给它即可。完整版（含逐步命令、故障排查、汇报格式）见 [`AI_SETUP_PROMPT.md`](./AI_SETUP_PROMPT.md)。

```text
把 https://github.com/gdjbdg5467/Cloudflare-TG-FileStreamBot 部署到 Cloudflare Workers。
参数：CF_API_TOKEN=<...>，API_ID=<...>，API_HASH=<...>，BOT_TOKEN=<...>，OWNER_ID=<...>，BIN_CHANNEL=<...>，DOMAIN=<...或留空>。
要求：只用 Workers + Durable Objects；不要打印任何密钥；凭据写 .dev.vars 并 gitignore；DO 迁移用 new_sqlite_classes。
步骤：验证令牌 → 克隆并安装 → typecheck → 生成 WEBHOOK_SECRET → 首次 wrangler deploy 拿 URL → 写入 7 个 secrets → set-webhook → /health 验证 → 若用自定义域名则更新 PUBLIC_URL 并用 --durable-objects-code-update-mode immediate 重新部署 → 发测试文件并验证直链完整下载与 Range 206。
最后汇报部署状态、URL、域名、webhook、验证结果，不要泄露密钥。
```

## 工作原理

1. Telegram webhook 把用户发来的文件推送到 Worker。
2. Worker 校验 `X-Telegram-Bot-Api-Secret-Token` 后，把更新交给单例 Durable Object。
3. Durable Object 用 [teleproto](https://www.npmjs.com/package/teleproto)（GramJS 的维护分支）维持 MTProto 会话，把文件转发到归档频道。
4. 根据消息 ID 生成 SHA-256 短哈希直链，例如 `https://your.domain/c43a3d74273`。
5. 访问直链时，Durable Object 按 512 KiB 分块从 Telegram DC 流式回源，支持 HTTP Range，返回 `206 Partial Content`。

会话字符串存在 Durable Object 的 SQLite 存储里，重启后不需要重新登录。

## 功能

- 仅 Workers / Durable Objects，无服务器、无容器
- Webhook 自动生成直链，并回复到原聊天
- 支持 `Range: bytes=...` 断点续传与视频拖动播放
- `file_reference` 过期时自动刷新
- `OWNER_ID` 白名单：只处理指定用户的文件
- 文件元数据缓存在 DO 内，命中后不重复解析
- 支持自定义域名；可关闭 `workers.dev` 入口

## 准备工作

1. 在 [my.telegram.org](https://my.telegram.org/apps) 创建应用，拿到 `API_ID` 和 `API_HASH`。
2. 用 [@BotFather](https://t.me/BotFather) 创建 bot，拿到 `BOT_TOKEN`。
3. 新建一个频道作为归档频道，把 bot 加进去并给发帖权限。获取频道 ID（形如 `-1001234567890`）。
4. 获取允许使用 bot 的用户 ID（您的 Telegram 数字 ID）。
5. 生成一个随机字符串作为 `WEBHOOK_SECRET`，例如：

   ```bash
   node -e "console.log(require('crypto').randomBytes(24).toString('hex'))"
   ```

## 一键部署（推荐）

点击顶部按钮，按提示授权 Cloudflare 并创建 Worker。部署完成后：

1. 在 Cloudflare 该 Worker 的 **Settings → Variables and Secrets** 中添加下面 7 个 secrets。
2. 用下面的命令注册 webhook（把域名换成你的 Worker 域名或自定义域名）。
3. 给 bot 发一个文件测试，bot 会回复一条直链。

> 一键部署使用仓库根目录的 `wrangler.jsonc`，默认开启 `workers.dev`，这样部署后能直接拿到访问地址。

## 手动部署

```bash
git clone https://github.com/gdjbdg5467/Cloudflare-TG-FileStreamBot.git
cd Cloudflare-TG-FileStreamBot
npm install

wrangler secret put API_ID
wrangler secret put API_HASH
wrangler secret put BOT_TOKEN
wrangler secret put OWNER_ID
wrangler secret put BIN_CHANNEL
wrangler secret put WEBHOOK_SECRET
wrangler secret put PUBLIC_URL

npm run deploy
```

`PUBLIC_URL` 填 Worker 的完整地址，不带尾斜杠，例如 `https://xxx.workers.dev`。

注册 webhook：

```bash
BOT_TOKEN=... WEBHOOK_SECRET=... node scripts/set-webhook.mjs https://你的域名
```

成功后访问 `https://你的域名/health`，应返回：

```json
{"status":"ok","telegram":"connected"}
```

## 环境变量

| 变量 | 说明 |
| --- | --- |
| `API_ID` | Telegram API ID |
| `API_HASH` | Telegram API Hash |
| `BOT_TOKEN` | BotFather 给的 token |
| `OWNER_ID` | 允许使用的用户数字 ID；其他人的文件会被忽略 |
| `BIN_CHANNEL` | 归档频道 ID，形如 `-100...` |
| `WEBHOOK_SECRET` | webhook 校验密钥，同时也保护 `/debug/*` |
| `PUBLIC_URL` | 生成直链使用的域名，如 `https://example.com` |
| `HASH_LENGTH` | 直链哈希长度，默认 `8`，通过 `vars` 配置 |

## 自定义域名与关闭 workers.dev

1. 在 Cloudflare 控制台给该 Worker 添加自定义域名，例如 `example.com`。
2. 更新 `PUBLIC_URL` secret：

   ```bash
   printf 'https://example.com' | wrangler secret put PUBLIC_URL
   ```

3. 重新注册 webhook 到新域名。
4. **重要**：Cloudflare 从 2026-10-30 起默认延迟更新 Durable Objects。改完 secret 后，活跃实例可能仍使用旧域名。用下面的命令让实例立即加载新配置：

   ```bash
   npx wrangler deploy --durable-objects-code-update-mode immediate
   ```

5. 如果要关闭 `workers.dev` 入口，使用仓库内的生产配置部署：

   ```bash
   npm run deploy:prod
   # 等价于 wrangler deploy -c wrangler.prod.jsonc
   ```

   `wrangler.prod.jsonc` 里设置了 `"workers_dev": false`。

## 接口

| 路径 | 说明 |
| --- | --- |
| `POST /telegram/webhook` | Telegram webhook，需带 `X-Telegram-Bot-Api-Secret-Token` |
| `GET /health` | 健康检查，会触发 bot 登录 |
| `GET /{hash}{messageId}` | 文件直链，支持 `Range` |
| `GET /debug/last` | 最近一条直链，需带 `X-Debug-Secret` |
| `GET /debug/message?id=...` | 检查归档频道消息，需带 `X-Debug-Secret` |

## 本地开发

```bash
cp .dev.vars.example .dev.vars
# 编辑 .dev.vars 填入凭据
npm run dev
npm run typecheck
```

`.dev.vars`、`.cf-token`、`.gh-token` 都已加入 `.gitignore`，不会被提交。

## 工具脚本

- `scripts/set-webhook.mjs`：一键注册 Telegram webhook。
- `scripts/rewrite-links.mjs`：批量把与 `OWNER_ID` 聊天中 bot 发出的旧域名链接改成新域名。需要环境变量 `API_ID`、`API_HASH`、`BOT_TOKEN`、`OWNER_ID`；可选 `OLD_DOMAINS`（逗号分隔，默认 `https://your-worker.workers.dev,http://127.0.0.1:8787`）和 `NEW_DOMAIN`（默认 `https://example.com`）。

## 已知限制

- 单 Durable Object 实例，原项目的多 bot 负载均衡在 Workers 架构下不适用。
- Durable Objects 长连接会计入 duration；免费额度下高频使用容易触顶，建议 Workers Paid。
- bot 不能调用 `messages.GetHistory`，项目改用 `channels.GetMessages + InputMessageID` 刷新归档频道消息。
- `file_reference` 自动刷新分支已实现，但只在真实过期场景下才会触发。
- 本仓库是重写版，与 Python 原版不共用 session / 缓存格式。

## 目录结构

```
src/
  index.ts            # Worker 路由、webhook 校验、旧域名跳转
  stream-session.ts   # Durable Object：MTProto 会话、归档、Range 流式下载
  file-meta.ts        # 文件定位序列化、哈希、Range 解析
  types.ts            # 环境变量类型
scripts/
  set-webhook.mjs     # 注册 Telegram webhook
  rewrite-links.mjs   # 批量替换 Telegram 消息中的旧域名
wrangler.jsonc        # 默认部署配置（适合一键部署）
wrangler.prod.jsonc   # 关闭 workers.dev 的生产配置
README.md             # 本说明
AI_SETUP_PROMPT.md    # 完整的 AI 搭建提示词
```
