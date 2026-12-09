# Yeet

[English](./README.md) | 简体中文

**原生 iOS 查词、系统「翻译」扩展与 Antigravity 零中转桌面端任务桥接工具。**

- 官方网站：[yeet.xheldon.com](https://yeet.xheldon.com/?lang=zh)
- 公开 TestFlight 公测（iOS / iPadOS）：[点此加入 TestFlight](https://testflight.apple.com/join/zrs3MFEd)
- 图文使用指南：[yeet.xheldon.com/guide](https://yeet.xheldon.com/guide?lang=zh)

本仓库开源了原生 iOS/macOS 客户端之外的全部配套组件，方便你完整审计通信链路、自行编译桌面桥接插件，并按需自部署个人中继：

- [`bridge/`](./bridge) — 开源 **Yeet Bridge**（`yeet-bridge`）Go 桌面端桥接插件，支持 macOS、Windows 与 Linux 上的 Antigravity。
- [`relay/`](./relay) — 可选的一键自部署 **Cloudflare Workers + Durable Objects** 中继模板（免费额度 $0/月、免绑卡、无官方中转）。
- [`website/`](./website) — Yeet 官网源码、[中英图文使用指南](https://yeet.xheldon.com/guide?lang=zh) 与隐私政策。

[![Deploy to Cloudflare](https://deploy.workers.cloudflare.com/button)](https://deploy.workers.cloudflare.com/?url=https://github.com/Xheldon/yeet/tree/main/relay)

---

## 三步快速上手

### 1. 在电脑端安装 `yeet-bridge` 插件

从开源源码一键编译安装 Antigravity 桥接插件（需要 Go 1.22+）：

```bash
curl -fsSL https://raw.githubusercontent.com/Xheldon/yeet/main/bridge/install.sh | bash
```

也可以手动克隆仓库编译：

```bash
git clone https://github.com/Xheldon/yeet.git
cd yeet/bridge
./scripts/build.sh
```

安装完成后重启 Antigravity，打开 `http://127.0.0.1:27125/pair`（或直接在 Antigravity 对话中让它展示 Yeet 配对二维码）。

### 2. 在 iPhone / iPad 安装 Yeet 并扫码配对

先通过 [公开 TestFlight 链接](https://testflight.apple.com/join/zrs3MFEd) 安装 Yeet，然后打开 **Yeet → 设置 → 模型与设备管理 → 扫码连接电脑**。

- **同一局域网 Wi-Fi**：通过 Bonjour 零配置开箱直连，无需任何额外设置。
- **离线词典**：内置 0ms 离线朗文词典（目前仅支持中英互译）。
- **自带 API Key（BYOK）**：在同一界面即可添加 OpenAI、Gemini、Groq、DeepSeek 或任意 OpenAI 兼容模型，密钥仅保存于本机 Apple 钥匙串。
- 想了解如何新建自定义 AI 模型 Tab、绑定 Antigravity 目标项目或设为系统默认翻译应用，请查看 [中文图文使用指南](https://yeet.xheldon.com/guide?lang=zh)。

### 3. 离家外网远程连接（按需可选）

Yeet 作者不提供也不经过任何官方中转服务器，出门切 5G 时可按需任选私有通道：

- **Cloudflare Workers 一键自部署**：点击上方 **Deploy to Cloudflare** 按钮一键部署到你自己的 Cloudflare 免费账号，把生成的 `*.workers.dev` 地址粘贴到 `http://127.0.0.1:27125/pair` 保存并重扫二维码。如需配置可选的 `RELAY_SECRET` 额外密钥锁，详见 [`relay/README.md`](./relay/README.md) 或 [图文指南](https://yeet.xheldon.com/guide?lang=zh#pairing)。
- **Tailscale / Surge Ponte**：终端执行 `tailscale serve --bg 27125` 后刷新 `/pair` 页面即可自动附带加密地址；也支持直接在配对页填入 Surge Ponte 地址。

---

## 价格与发布状态

- **iOS / iPadOS**：[公开 TestFlight 免费公测中](https://testflight.apple.com/join/zrs3MFEd)，正式上架 App Store 后采用一次性买断制，无订阅。
- **macOS**：将免费推出。

## 联系方式

- 邮箱：[xheldondev@gmail.com](mailto:xheldondev@gmail.com)
- 问题反馈：[github.com/Xheldon/yeet/issues](https://github.com/Xheldon/yeet/issues)

## 开源协议

MIT
