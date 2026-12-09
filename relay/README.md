# Yeet Relay (Cloudflare Workers + SQLite Durable Objects)

Optional one-click self-hosted HTTPS/WebSocket relay for **Yeet**, deployed entirely to **your own Cloudflare account** (Free Plan, $0/month, no credit card required).

[![Deploy to Cloudflare](https://deploy.workers.cloudflare.com/button)](https://deploy.workers.cloudflare.com/?url=https://github.com/Xheldon/yeet/tree/main/relay)

## Why self-host your own relay?

- **Zero vendor relay**: Yeet never routes your tasks, notes, or screenshots through a developer-hosted server.
- **No VPN conflicts**: Unlike mesh VPNs, Yeet talks to your Cloudflare Worker over standard HTTPS, so it coexists cleanly with Shadowrocket, Surge, Clash, or corporate VPNs.
- **Free tier friendly**: Uses Cloudflare Workers Free Plan + SQLite Durable Objects with WebSocket Hibernation (personal usage stays well under 0.1% of the free quota).
- **Verified at the edge**: Requests must pass `SHA-256` token hash verification before reaching your desktop bridge. Binary WebSocket framing supports attachments up to 20 MB without Base64 bloat.

## 3-Step Setup

1. **Deploy**: Click **Deploy to Cloudflare** above to deploy `yeet-relay` to your own Cloudflare account (~1 minute). Visit `https://yeet-relay.<your-subdomain>.workers.dev` and confirm you see `{"ok":true,"service":"yeet-relay",...}`.
2. **Paste into `yeet-bridge`**: Open `http://127.0.0.1:27125/pair` on your computer, paste your `*.workers.dev` URL into the **Cloudflare Private Relay** input, leave `RELAY_SECRET` blank (optional), and click **Save & Connect**.
3. **Rescan QR in Yeet**: Once the pairing page shows **Cloudflare relay connected**, open Yeet on iPhone/iPad → **Settings → Models & Devices → Scan QR to connect**. Yeet still prefers direct local Wi-Fi when at home and falls back to your Cloudflare Worker on 5G/remote networks.

## Optional: Setting `RELAY_SECRET` (Extra Bridge Lock)

By default, `RELAY_SECRET` is **unset and optional** — mobile requests are already verified at the edge against your paired device's `SHA-256` token hash. If you also want to lock down which desktop `yeet-bridge` instances are allowed to attach to your Worker URL, set `RELAY_SECRET` after deployment:

### Option A: Cloudflare Dashboard (No CLI required)
1. Open the [Cloudflare Dashboard](https://dash.cloudflare.com/) → **Compute (Workers)** → **Workers & Pages** → select your deployed Worker (e.g. `yeet-relay`).
2. Go to **Settings** → **Variables and Secrets** → click **+ Add**.
3. Choose Type: **Secret**, set Variable name: `RELAY_SECRET`, and enter any random string (for example from `openssl rand -hex 24`).
4. Click **Deploy** (or **Save and deploy**).
5. Open `http://127.0.0.1:27125/pair` on your computer, paste the **exact same value** into the `RELAY_SECRET` input field, and click **Save & Connect**.

### Option B: Wrangler CLI
```bash
npx wrangler secret put RELAY_SECRET
```
Then enter the same value on `http://127.0.0.1:27125/pair` and click **Save & Connect**.

---

## 可选：配置中继密钥 `RELAY_SECRET`（中文说明）

一键部署时默认**不设置** `RELAY_SECRET`，配对页留空即可直接正常使用（手机端每次请求在边缘节点已通过设备配对 Token 的 `SHA-256` 哈希校验）。如果你想额外限制“只有持有此密钥的桌面端 `yeet-bridge` 才能接入你的 Worker 地址”，部署完成后可按以下步骤配置：

1. 登录 [Cloudflare Dashboard](https://dash.cloudflare.com/) → 左侧进入 **Compute (Workers)** → **Workers & Pages** → 点进你刚部署的 Worker（例如 `yeet-relay`）。
2. 切换到 **Settings（设置）** → 找到 **Variables and Secrets（变量和机密）** → 点击 **+ Add（添加）**。
3. **Type（类型）** 选 **Secret（机密）**，**Variable name（变量名）** 填 `RELAY_SECRET`，**Value（值）** 填任意自定义的随机密码（例如终端执行 `openssl rand -hex 24` 生成），点击 **Deploy / 保存并部署**。
4. 回到电脑本地配对页 `http://127.0.0.1:27125/pair`，将完全一致的密码填进 `中继密钥 RELAY_SECRET` 输入框，点击 **保存并连接** 即可。

## Local Development

```bash
npm install
npm run dev
npm run deploy
```

## License

MIT
