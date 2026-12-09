# Yeet

English | [简体中文](./README.zh-CN.md)

**Native iOS lookup, system Translate extension, and zero-relay desktop agent bridge for Antigravity.**

- Website: [yeet.xheldon.com](https://yeet.xheldon.com)
- Open TestFlight Beta (iOS / iPadOS): [Join via TestFlight](https://testflight.apple.com/join/zrs3MFEd)
- Illustrated User Guide: [yeet.xheldon.com/guide](https://yeet.xheldon.com/guide)

This repository open-sources every companion component outside the native iOS/macOS app so you can audit the entire networking stack, build the desktop bridge yourself, and self-host your own optional relay:

- [`bridge/`](./bridge) — Open-source **Yeet Bridge** (`yeet-bridge`) Go sidecar plugin for Antigravity on macOS, Windows, and Linux.
- [`relay/`](./relay) — Optional one-click self-hosted **Cloudflare Workers + Durable Objects** relay template ($0/mo free tier, zero vendor relay).
- [`website/`](./website) — Yeet official website, [illustrated user guide](https://yeet.xheldon.com/guide), and privacy policy.

[![Deploy to Cloudflare](https://deploy.workers.cloudflare.com/button)](https://deploy.workers.cloudflare.com/?url=https://github.com/Xheldon/yeet/tree/main/relay)

---

## Quick Start (3 Steps)

### 1. Install `yeet-bridge` on your computer

Install the open-source Antigravity plugin from source (requires Go 1.22+):

```bash
curl -fsSL https://raw.githubusercontent.com/Xheldon/yeet/main/bridge/install.sh | bash
```

Or clone and build manually:

```bash
git clone https://github.com/Xheldon/yeet.git
cd yeet/bridge
./scripts/build.sh
```

Restart Antigravity, then open `http://127.0.0.1:27125/pair` (or ask Antigravity to show the Yeet pairing QR code).

### 2. Install Yeet on iPhone/iPad & scan the QR code

Install Yeet from the [Open TestFlight Beta](https://testflight.apple.com/join/zrs3MFEd), then open **Yeet → Settings → Models & Devices → Scan QR to connect**.

- Over the **same local Wi-Fi**, Yeet connects directly over LAN (Bonjour) with zero extra setup.
- Built-in 0ms offline dictionary currently supports **English ↔ Chinese** only.
- Add your own AI API keys (OpenAI, Gemini, Groq, DeepSeek, or any OpenAI-compatible API) in the same screen; keys stay strictly in your Apple Keychain.
- Need help creating custom AI Model tabs, Antigravity project tabs, or default entry tabs? Read the [Illustrated User Guide](https://yeet.xheldon.com/guide).

### 3. Remote access away from home (Optional)

Choose whichever private path fits your setup — Yeet never runs a central relay server:

- **Cloudflare Workers (1-Click)**: Click **Deploy to Cloudflare** above, paste your `*.workers.dev` URL into `http://127.0.0.1:27125/pair`, and rescan. For optional `RELAY_SECRET` hardening steps, see [`relay/README.md`](./relay/README.md).
- **Tailscale / Surge Ponte**: Run `tailscale serve --bg 27125` and refresh `/pair` (or paste your Surge Ponte endpoint directly).

---

## Pricing & Availability

- **iOS / iPadOS**: Free during [Open TestFlight Beta](https://testflight.apple.com/join/zrs3MFEd); one-time purchase on App Store release (no subscription).
- **macOS**: Launching for free.

## Contact

- Email: [xheldondev@gmail.com](mailto:xheldondev@gmail.com)
- Issues: [github.com/Xheldon/yeet/issues](https://github.com/Xheldon/yeet/issues)

## License

MIT
