---
name: yeet-pair
description: Open or display the local QR pairing page for Yeet to connect an iPhone/iPad to this Antigravity desktop instance. Use when the user asks for the Yeet pairing QR code, pairing link, or connection status.
---

# Yeet Pairing

When the user asks to pair Yeet or show the pairing QR code:

1. Verify the local sidecar is healthy:
   ```bash
   curl -sS http://127.0.0.1:27125/healthz
   ```
2. Open the localhost-only pairing page in the system browser:
   - macOS: `open http://127.0.0.1:27125/pair`
   - Windows: `start http://127.0.0.1:27125/pair`
   - Linux: `xdg-open http://127.0.0.1:27125/pair`
3. Tell the user they can scan the QR code in Yeet (iPhone/iPad → Settings → Models & Connections → Scan QR), and mention that for remote access over Tailscale they can run `tailscale serve --bg 27125` and refresh `/pair`.
