(() => {
  const TESTFLIGHT_URL = "https://testflight.apple.com/join/zrs3MFEd";

  const STRINGS = {
    en: {
      "nav.home": "Home",
      "nav.quickstart": "Quick Start",
      "nav.guide": "User Guide",
      "nav.capabilities": "Capabilities",
      "nav.privacy": "Privacy",
      "hero.title": "Yeet it straight to your Mac.",
      "hero.sub":
        "Turn iOS Share and system Translate into a zero-relay remote for Antigravity, with a 0ms offline EN↔ZH dictionary and BYOK AI lookup.",
      "hero.cta": "Join Open TestFlight",
      "hero.secondary": "Read User Guide",
      "setup.title": "Set up Yeet in 3 steps",
      "setup.sub":
        "Yeet never routes your requests through a vendor server. Install the open-source bridge on your computer, scan once on iPhone, and optionally attach your own remote path.",
      "setup.s1.title": "Install yeet-bridge on your Mac or Windows",
      "setup.s1.desc":
        "Install the open-source Antigravity bridge plugin from GitHub (requires Go 1.22+). It runs locally on port 27125 and never phones home.",
      "setup.s1.note":
        'Restart Antigravity, then open <span class="inline-code">http://127.0.0.1:27125/pair</span> (or ask Antigravity for the Yeet pairing QR code).',
      "setup.s2.title": "Install Yeet on iPhone and scan the QR code",
      "setup.s2.desc":
        "Open Yeet, go to Settings → Models & Devices, and tap Scan QR to connect. Over the same local Wi-Fi, Yeet discovers your computer over Bonjour and works immediately with zero extra configuration.",
      "setup.s2.note":
        'Need help adding AI models, custom Tabs, or task services? See the <a class="link-quiet" href="guide.html">illustrated User Guide</a>.',
      "setup.s3.title": "Connect away from home (Optional)",
      "setup.s3.desc":
        "Need to dispatch tasks over 5G or outside your home network? Pick whichever private path fits your workflow:",
      "setup.tabs.cf": "Cloudflare 1-Click",
      "setup.tabs.ts": "Tailscale / Surge Ponte",
      "setup.tabs.lan": "Local Wi-Fi only",
      "setup.panels.cf":
        'Deploy the open-source Workers + Durable Objects relay to your own Cloudflare free account ($0/mo, no credit card, no VPN conflicts). Paste the generated workers.dev URL into 127.0.0.1:27125/pair (leave RELAY_SECRET blank by default, or <a class="link-quiet" href="guide.html#pairing">configure an optional secret</a>) and rescan the QR code.',
      "setup.deployBtn": "Deploy to Cloudflare",
      "setup.inspectRelay": "Inspect relay source",
      "setup.panels.ts":
        "Already running Tailscale? Expose your local bridge on your tailnet and refresh the pairing page to include the HTTPS endpoint automatically. Surge Ponte URLs are also supported directly on the pairing page.",
      "setup.panels.lan":
        "No extra setup needed. As long as your iPhone and Mac are on the same Wi-Fi network, Yeet connects straight to your computer via Bonjour with zero external dependencies.",
      "setup.caption": "Settings → Models & Devices in Yeet on iPhone",
      "cap.title": "Built into the system surfaces you already use",
      "cap.sub":
        "One native iOS tool that bridges quick reading lookups and real desktop agent work without breaking flow.",
      "cap.r1.title": "Share articles and crash screenshots straight to Antigravity",
      "cap.r1.desc":
        "Share any webpage from Safari or bug screenshot from Photos through the iOS Share Sheet, pick a preset prompt, and hit Yeet. Your Mac receives the task and attachments live in the target project while you keep reading.",
      "cap.r2.title": "Turn the iOS system Translate menu into a research trigger",
      "cap.r2.desc":
        "Set Yeet as your default iOS translation app. Highlight any word or technical concept in Safari, tap Translate, and either inspect it on the spot or spawn a deep-dive study thread on your Mac without leaving the page.",
      "cap.r3.title": "0ms offline EN↔ZH dictionary, BYOK AI, and custom model tabs",
      "cap.r3.desc":
        "Look up words instantly with the bundled offline dictionary (currently English ↔ Chinese only), switch to streaming BYOK AI explanations, or create one-tap custom tabs backed by OpenAI, Gemini, Groq, DeepSeek, or any OpenAI-compatible API.",
      "cap.r4.title": "Open networking stack and honest one-time pricing",
      "cap.r4.desc":
        "Both yeet-bridge and the optional Cloudflare Workers relay are MIT open source in a single repository so you can audit every byte leaving your phone. Free during open TestFlight beta; one-time purchase when launching on the App Store. Yeet for macOS will launch for free.",
      "close.title": "Try Yeet on iPhone and iPad",
      "close.sub":
        "Open TestFlight beta is free to test with zero signup. One-time purchase on App Store release, no subscription. Yeet for macOS will be free.",
      "close.cta": TESTFLIGHT_URL ? "Join Open TestFlight" : "Follow TestFlight Release on GitHub",
      "close.repo": "View source on GitHub",
      copy: "Copy",
      copied: "Copied",

      // User Guide page
      "guide.title": "How to configure Yeet",
      "guide.sub":
        "A visual walkthrough of adding your own AI models, pairing your desktop over LAN or Cloudflare Workers (including optional RELAY_SECRET), creating custom Tabs, and wiring Yeet into iOS Translate and Share Sheet.",
      "guide.toc.models": "Add AI Models",
      "guide.toc.pairing": "Pair Desktop & RELAY_SECRET",
      "guide.toc.tabs": "Manage Tabs & Defaults",
      "guide.toc.addtab": "Add Model / Task Tabs",
      "guide.toc.system": "iOS Translate & Prompts",
      "guide.s1.title": "Add your own AI models (BYOK)",
      "guide.s1.lead":
        "Yeet does not bundle a cloud AI subscription. Add your own API keys once, and share them across AI Lookup, Full-Text Translate, and custom AI Tabs.",
      "guide.s1.p1":
        '<strong>Where to open:</strong> Go to <span class="inline-code">Settings → Models &amp; Devices → + Add AI Model</span>.',
      "guide.s1.p2":
        "<strong>Supported providers:</strong> Pick OpenAI, Gemini, Groq, DeepSeek, or any OpenAI-compatible API endpoint by setting the Base URL, Model ID, and API key.",
      "guide.s1.p3":
        "<strong>Keychain storage:</strong> API keys stay strictly inside your device Apple Keychain and are shared securely with the iOS Translate and Share extensions.",
      "guide.s1.p4":
        "<strong>Default model &amp; test:</strong> Turn on <strong>Use as Default Model</strong> if you want AI Lookup and Full-Text Translate to use it automatically, then tap <strong>Test Connection</strong> to verify before saving.",
      "guide.s1.caption": "Settings → Models & Devices → Add AI Model",

      "guide.s2.title": "Pair your computer via QR & optional RELAY_SECRET",
      "guide.s2.lead":
        "Connect your iPhone or iPad directly to your Mac or Windows computer running the open-source yeet-bridge plugin.",
      "guide.s2.p1":
        '<strong>Start the desktop bridge:</strong> Install <span class="inline-code">yeet-bridge</span> (see Quick Start), restart Antigravity, and open <span class="inline-code">http://127.0.0.1:27125/pair</span> on your computer.',
      "guide.s2.p2":
        '<strong>Scan on iPhone:</strong> Open <span class="inline-code">Settings → Models &amp; Devices → Scan QR to connect</span>. On the same Wi-Fi network, Yeet connects directly via Bonjour with zero extra setup.',
      "guide.s2.p3":
        '<strong>Remote access over 5G (optional):</strong> Run <span class="inline-code">tailscale serve --bg 27125</span>, enter a Surge Ponte URL, or deploy the 1-click <a class="link-quiet" href="https://deploy.workers.cloudflare.com/?url=https://github.com/Xheldon/yeet/tree/main/relay" target="_blank" rel="noopener">Cloudflare Workers relay</a> and paste your <span class="inline-code">*.workers.dev</span> URL into <span class="inline-code">/pair</span>, then rescan the QR code.',
      "guide.s2.secretTitle": "Where to set Cloudflare RELAY_SECRET (Optional)",
      "guide.s2.secretIntro":
        'By default, <span class="inline-code">RELAY_SECRET</span> is unset and optional: leave it blank on <span class="inline-code">127.0.0.1:27125/pair</span> to use zero-config deployment (every mobile request is already verified at the edge by your per-device <span class="inline-code">SHA-256</span> token hash). If you want an extra lock restricting which desktop bridge can connect to your Worker URL:',
      "guide.s2.secret1":
        'Open <strong>Cloudflare Dashboard</strong> → <strong>Compute (Workers)</strong> → <strong>Workers &amp; Pages</strong> → click your deployed <span class="inline-code">yeet-relay</span> Worker.',
      "guide.s2.secret2":
        "Go to <strong>Settings</strong> → <strong>Variables and Secrets</strong> → click <strong>+ Add</strong>.",
      "guide.s2.secret3":
        'Set Type to <strong>Secret</strong>, Variable name to <span class="inline-code">RELAY_SECRET</span>, and Value to any random password (e.g. from <span class="inline-code">openssl rand -hex 24</span>), then click <strong>Deploy</strong>.',
      "guide.s2.secret4":
        'Paste the exact same password into the <span class="inline-code">RELAY_SECRET</span> input on <span class="inline-code">http://127.0.0.1:27125/pair</span> and click <strong>Save &amp; Connect</strong>.',
      "guide.s2.caption": "Settings → Models & Devices → Scan QR to connect",

      "guide.s3.title": "Manage Tabs & set default entry points",
      "guide.s3.lead":
        "Control which channels appear in the top Tab bar and pick a different default landing Tab for each iOS entry surface.",
      "guide.s3.p1":
        '<strong>Per-entry defaults:</strong> In <span class="inline-code">Settings → Tab Management</span>, assign separate default Tabs for <strong>Opening App</strong> (for example Dictionary), <strong>System Translate Menu</strong> (Dictionary or AI Lookup), and <strong>System Share Menu</strong> (for example your Antigravity project Tab).',
      "guide.s3.p2":
        "<strong>Reorder &amp; toggle:</strong> Long-press and drag any row (or tap <strong>Edit</strong>) to change the left-to-right Tab order everywhere in Yeet. Toggle switches to show or hide individual Tabs.",
      "guide.s3.p3":
        "<strong>Offline dictionary scope:</strong> The built-in 0ms offline dictionary currently supports <strong>English ↔ Chinese</strong> only. For other languages, enable AI Lookup or add a custom AI Model Tab.",
      "guide.s3.caption": "Settings → Tab Management",

      "guide.s4.title": "Add custom AI Model & Task Service Tabs",
      "guide.s4.lead":
        "Tap + Add Tab at the bottom of Tab Management to build dedicated one-tap channels for specific models, desktop workspaces, or webhooks.",
      "guide.s4.p1":
        '<strong>Antigravity Task Service Tab:</strong> Select <strong>Antigravity</strong> as the Service, pick your paired computer, and tap <strong>Refresh projects &amp; chats</strong>. Bind a default target project (such as <span class="inline-code">paper-digest</span> or <span class="inline-code">issue-triage</span>), choose whether to start a new conversation or append to an existing one, pick an optional Model Tier, and attach tab-specific Preset Prompts.',
      "guide.s4.p2":
        "<strong>Custom AI Model Tab:</strong> Select <strong>AI Model</strong> as the Service, choose any model you added in Step 01 (OpenAI, Gemini, Groq, DeepSeek, etc.), and write a tailored system prompt such as grammar coaching, code review, or concise TL;DR.",
      "guide.s4.p3":
        "<strong>Custom HTTP Webhook Tab:</strong> Select <strong>HTTP</strong> to send highlighted text or shared pages straight to your own automation server, n8n workflow, or private webhook.",
      "guide.s4.caption": "Tab Management → + Add Tab",

      "guide.s5.title": "Set as Default iOS Translation App & Preset Prompts",
      "guide.s5.lead":
        "Wire Yeet into iOS system menus so you never have to copy-paste between apps.",
      "guide.s5.p1":
        '<strong>Default Translation App:</strong> Tap <strong>Set as Default Translation App</strong> inside Yeet Settings (or go to iOS <span class="inline-code">Settings → Apps → Default Apps → Translation → Yeet</span>). Highlight any term in Safari, Mail, or PDFs and tap <strong>Translate</strong> to launch Yeet inline.',
      "guide.s5.p2":
        '<strong>Global Preset Prompts:</strong> Open <span class="inline-code">Settings → Global Preset Prompts</span> to manage reusable one-tap instructions (such as summarizing an article or diagnosing a screenshot) available inside both Share Sheet and Translate panels.',
      "guide.s5.p3":
        "<strong>Pin Yeet in iOS Share Sheet:</strong> In Safari or Photos, tap Share, scroll the app icon row to the far right, tap <strong>More → Edit</strong>, and add <strong>Yeet</strong> to Favorites so it sits at the front.",
      "guide.s5.caption": "Settings → Global Preset Prompts & Default Translation App",

      "guide.close.title": "Ready to start?",
      "guide.close.sub":
        "Install yeet-bridge on your computer, grab the open TestFlight beta on iOS, or open an issue on GitHub if you hit any snag.",
      "guide.close.cta": "Back to Quick Start",
      "guide.close.issues": "Ask a question on GitHub",
    },
    zh: {
      "nav.home": "首页",
      "nav.quickstart": "快速上手",
      "nav.guide": "使用指南",
      "nav.capabilities": "核心能力",
      "nav.privacy": "隐私说明",
      "hero.title": "手机一弹，Mac 立刻开干。",
      "hero.sub":
        "把 iOS 系统分享与系统「翻译」变成 Antigravity 零中转遥控器，内置 0ms 离线中英词典与自带 Key AI 查词。",
      "hero.cta": "加入公开 TestFlight",
      "hero.secondary": "查看图文指南",
      "setup.title": "三步上手 Yeet",
      "setup.sub":
        "作者不提供也不经过任何官方中转服务器。先在电脑装好开源桥接插件，手机扫码配对即可局域网直连，外网通道按需任选。",
      "setup.s1.title": "第一步：在 Mac / Windows 安装 yeet-bridge 插件",
      "setup.s1.desc":
        "从 GitHub 开源源码一键编译安装 Antigravity 桥接插件（需 Go 1.22+）。仅监听本机 27125 端口，不向任何外部服务器上报数据。",
      "setup.s1.note":
        '安装完成后重启 Antigravity，打开 <span class="inline-code">http://127.0.0.1:27125/pair</span>（或在 Antigravity 对话里直接让它展示 Yeet 配对二维码）。',
      "setup.s2.title": "第二步：手机安装 Yeet 并扫码配对",
      "setup.s2.desc":
        "打开 iPhone 上的 Yeet → 设置 → 模型与设备管理 → 点击「扫码连接电脑」。同一局域网 Wi-Fi 下通过 Bonjour 开箱直连，无需任何额外配置。",
      "setup.s2.note":
        '想知道如何添加 AI 模型、自定义 Tab 或任务服务？查看完整 <a class="link-quiet" href="guide.html">图文使用指南</a>。',
      "setup.s3.title": "第三步：离家外网远程连接（按需可选）",
      "setup.s3.desc":
        "出门切 5G 也想随手给电脑派活？按你的网络环境任选一种私有通道：",
      "setup.tabs.cf": "Cloudflare 一键模板",
      "setup.tabs.ts": "Tailscale / Surge Ponte",
      "setup.tabs.lan": "仅局域网直连",
      "setup.panels.cf":
        '点击下方按钮，将本仓库内的 Workers + Durable Objects 中继一键部署到你自己的 Cloudflare 免费账号（$0/月、免绑卡、不与小火箭/Surge/Clash 冲突）。把生成的 workers.dev 地址粘贴到 127.0.0.1:27125/pair（中继密钥默认留空即可，也可 <a class="link-quiet" href="guide.html#pairing">按指南配置可选 RELAY_SECRET</a>），保存后重扫二维码。',
      "setup.deployBtn": "Deploy to Cloudflare",
      "setup.inspectRelay": "查看中继源码",
      "setup.panels.ts":
        "如果你已经在用 Tailscale，执行下面一行命令并刷新配对页即可自动附带加密远端地址；也支持直接在配对页填入 Surge Ponte 地址。",
      "setup.panels.lan":
        "无需任何额外配置。只要手机和电脑连着同一个 Wi-Fi，Yeet 会自动通过局域网 Bonjour 直连电脑。",
      "setup.caption": "iPhone 端 Yeet「设置 → 模型与设备管理」界面",
      "cap.title": "长在 iOS 原生入口里的极速工具",
      "cap.sub":
        "不打断阅读心流，把轻量查词与重度桌面端 Agent 派活收进同一个克制入口。",
      "cap.r1.title": "Safari 好文与报错截图，系统分享直达 Antigravity",
      "cap.r1.desc":
        "在 Safari 分享整页文章，或在相册里选中 Xcode 崩溃截图分享给 Yeet，点选预设指令按下 Yeet!，电脑端目标项目立即接单整理笔记或排查根因。",
      "cap.r2.title": "接管 iOS 系统「翻译」菜单，划词即派深度调研",
      "cap.r2.desc":
        "将 Yeet 设为系统默认翻译应用后，在任意 App 划选术语点「翻译」，既可当场查词，也能切到项目 Tab 让 Mac 自动新建深度笔记，全程不离开当前页面。",
      "cap.r3.title": "0ms 离线中英词典、自带 Key AI 查词与自定义模型 Tab",
      "cap.r3.desc":
        "内置零延迟离线词典（目前仅支持中英互译），支持自带 API Key 流式 Markdown 详查，还能用 ChatGPT、Gemini、Groq、DeepSeek 等任意兼容模型新建一键专属 Tab。",
      "cap.r4.title": "通信链路全开源，诚实一次性买断",
      "cap.r4.desc":
        "桌面桥接插件 yeet-bridge 与可选 Cloudflare 中继模板均在同一公开仓库 MIT 开源，通信链路完全可审计。当前开放 TestFlight 免费公测，正式版采用一次性买断制，无订阅；Yeet for macOS 将免费推出。",
      "close.title": "立即在 iPhone / iPad 上体验 Yeet",
      "close.sub":
        "公开 TestFlight 免费公测中，无需注册账号。正式版一次性买断，无订阅；macOS 版将免费推出。",
      "close.cta": TESTFLIGHT_URL ? "加入公开 TestFlight" : "前往 GitHub 获取 TestFlight 公测链接",
      "close.repo": "查看 GitHub 开源仓库",
      copy: "复制",
      copied: "已复制",

      // User Guide page (ZH)
      "guide.title": "Yeet 图文使用指南",
      "guide.sub":
        "手把手配置自带 Key AI 模型、扫码配对桌面端与 Cloudflare 可选 RELAY_SECRET 密钥、管理 Tab 与入口默认行为，以及接管 iOS 系统翻译和分享菜单。",
      "guide.toc.models": "添加 AI 模型",
      "guide.toc.pairing": "扫码配对与中继密钥",
      "guide.toc.tabs": "管理 Tab 与默认入口",
      "guide.toc.addtab": "添加模型 / 任务 Tab",
      "guide.toc.system": "系统翻译与预设指令",
      "guide.s1.title": "添加 AI 模型（自带 API Key）",
      "guide.s1.lead":
        "Yeet 不捆绑云端 AI 订阅。填一次自己的 API Key，即可在「AI 查词」「全文翻译」与自定义 AI Tab 之间通用。",
      "guide.s1.p1":
        '<strong>进入路径：</strong>打开 Yeet → <span class="inline-code">设置 → 模型与设备管理 → + 添加 AI 模型</span>。',
      "guide.s1.p2":
        "<strong>支持的服务商：</strong>支持 OpenAI、Gemini、Groq、DeepSeek 以及任意 OpenAI 兼容接口，按提示填写 API 地址、模型 ID 与 API 密钥即可。",
      "guide.s1.p3":
        "<strong>本地钥匙串加密保存：</strong>API 密钥仅保存在本机 Apple 钥匙串中，系统翻译面板与分享扩展可直接安全复用，绝不上传第三方。",
      "guide.s1.p4":
        "<strong>设为默认与连通测试：</strong>开启「<strong>设为默认模型</strong>」后，「AI 查词」与「全文翻译」会自动跟随该模型；保存前可点击「<strong>测试连接</strong>」确认可用。",
      "guide.s1.caption": "设置 → 模型与设备管理 → 添加 AI 模型",

      "guide.s2.title": "扫码配对电脑与 Cloudflare 中继密钥配置",
      "guide.s2.lead":
        "把 iPhone / iPad 直接连上电脑端开源的 yeet-bridge 插件，零官方中转派发任务与截图。",
      "guide.s2.p1":
        '<strong>打开电脑配对页：</strong>在 Mac / Windows 装好 <span class="inline-code">yeet-bridge</span> 并重启 Antigravity 后，浏览器访问 <span class="inline-code">http://127.0.0.1:27125/pair</span> 显示配对二维码。',
      "guide.s2.p2":
        '<strong>手机扫码配对：</strong>在 Yeet 进入 <span class="inline-code">设置 → 模型与设备管理 → 扫码连接电脑</span>。同一局域网 Wi-Fi 下通过 Bonjour 零配置开箱直连。',
      "guide.s2.p3":
        '<strong>外网 5G 远程连接（可选）：</strong>支持 <span class="inline-code">tailscale serve --bg 27125</span>、Surge Ponte，或点击 <a class="link-quiet" href="https://deploy.workers.cloudflare.com/?url=https://github.com/Xheldon/yeet/tree/main/relay" target="_blank" rel="noopener">一键部署 Cloudflare 中继</a> 后，把生成的 <span class="inline-code">*.workers.dev</span> 地址粘贴到 <span class="inline-code">/pair</span> 保存并重扫二维码。',
      "guide.s2.secretTitle": "Cloudflare 中继密钥 RELAY_SECRET 在哪里设置？（可选）",
      "guide.s2.secretIntro":
        '一键部署默认<strong>不启用</strong> <span class="inline-code">RELAY_SECRET</span>，配对页留空即可正常使用（手机端请求在边缘节点已强制通过设备配对 Token 的 <span class="inline-code">SHA-256</span> 哈希校验）。如果你想额外加一层锁，只允许持有密钥的桌面端接入你的 Worker 地址，部署完成后按以下 4 步设置：',
      "guide.s2.secret1":
        '登录 <strong>Cloudflare Dashboard</strong> → 左侧进入 <strong>Compute (Workers)</strong> → <strong>Workers &amp; Pages</strong> → 点击你部署的 <span class="inline-code">yeet-relay</span> Worker。',
      "guide.s2.secret2":
        "切换到 <strong>Settings（设置）</strong> → 找到 <strong>Variables and Secrets（变量和机密）</strong> → 点击 <strong>+ Add（添加）</strong>。",
      "guide.s2.secret3":
        '<strong>Type</strong> 选择 <strong>Secret（机密）</strong>，<strong>Variable name</strong> 填写 <span class="inline-code">RELAY_SECRET</span>，<strong>Value</strong> 填入任意随机密码（如终端执行 <span class="inline-code">openssl rand -hex 24</span> 生成），点击 <strong>Deploy / 保存并部署</strong>。',
      "guide.s2.secret4":
        '回到本机配对页 <span class="inline-code">http://127.0.0.1:27125/pair</span>，把完全一致的密码填进 <span class="inline-code">中继密钥 RELAY_SECRET</span> 输入框，点击 <strong>保存并连接</strong> 即可。',
      "guide.s2.caption": "设置 → 模型与设备管理 → 扫码连接电脑",

      "guide.s3.title": "管理 Tab 与各入口默认打开页",
      "guide.s3.lead":
        "按使用场景分别指定默认落点，自由调整顶部 Tab 栏的显示与先后顺序。",
      "guide.s3.p1":
        '<strong>按入口指定默认 Tab：</strong>在 <span class="inline-code">设置 → Tab 管理</span> 顶部，可分别为「<strong>进入应用时</strong>」（如词典）、「<strong>系统翻译菜单</strong>」（如词典或 AI 查词）和「<strong>系统分享菜单</strong>」（如 Antigravity 项目 Tab）设置各自的默认 Tab。',
      "guide.s3.p2":
        "<strong>拖拽排序与开关：</strong>长按行直接上下拖动（或点击右上角「<strong>编辑</strong>」）即可同步调整主界面、系统翻译和系统分享中顶部 Tab 的从左到右顺序；右侧开关可随时启用或隐藏。",
      "guide.s3.p3":
        "<strong>离线词典语言说明：</strong>内置 0ms 离线朗文词典目前仅支持<strong>中英互译</strong>；查询其他语言请开启「AI 查词」或新建自定义 AI 模型 Tab。",
      "guide.s3.caption": "设置 → Tab 管理",

      "guide.s4.title": "添加自定义 AI 模型 Tab 与任务服务 Tab",
      "guide.s4.lead":
        "点击 Tab 管理底部的「+ 添加 Tab」，把常用模型、电脑工作区或 Webhook 固定成一键频道。",
      "guide.s4.p1":
        '<strong>添加 Antigravity 任务服务 Tab：</strong>接入服务选择「<strong>Antigravity</strong>」，选定目标电脑后点击「<strong>刷新项目与对话</strong>」，即可绑定默认投递项目（如 <span class="inline-code">paper-digest</span>、<span class="inline-code">issue-triage</span>）、目标对话（每次新建或追加到指定对话）、可选模型档位以及该 Tab 专属的预设指令。',
      "guide.s4.p2":
        "<strong>添加自定义 AI 模型 Tab：</strong>接入服务选择「<strong>AI 模型</strong>」，选用第一步配好的任意模型（OpenAI、Gemini、Groq、DeepSeek 等），并写一段专属提示词（如语法精讲、代码审查、三句话总结）。",
      "guide.s4.p3":
        "<strong>添加自定义 HTTP 任务 Tab：</strong>接入服务选择「<strong>HTTP</strong>」，可将选中文本或分享链接通过自定义请求发送到你的 n8n、快捷指令服务或私有 Webhook。",
      "guide.s4.caption": "Tab 管理 → + 添加 Tab",

      "guide.s5.title": "设为系统默认翻译应用与全局预设指令",
      "guide.s5.lead":
        "接入 iOS 原生系统入口，看文章、看报错全程免切换复制粘贴。",
      "guide.s5.p1":
        '<strong>设为默认翻译应用：</strong>在 Yeet 设置页点击「<strong>设为默认翻译应用</strong>」（或前往 iOS <span class="inline-code">设置 → App → 默认 App → 翻译 → Yeet</span>）。之后在 Safari、邮件或 PDF 中划选任意术语点「翻译」，即可原地弹出 Yeet。',
      "guide.s5.p2":
        '<strong>全局预设指令：</strong>打开 <span class="inline-code">设置 → 全局预设指令</span>，把高频指令（如「用中文总结 3 条核心要点」「分析这张报错截图并定位根因」）存成快捷按钮，系统分享与翻译面板都能一键点选。',
      "guide.s5.p3":
        "<strong>把 Yeet 置顶到分享菜单：</strong>在 Safari 或相册点分享后，将 App 图标行滑到最右侧，点「<strong>更多 → 编辑</strong>」，把 <strong>Yeet</strong> 加入个人收藏即可排在最前。",
      "guide.s5.caption": "设置 → 全局预设指令与设为默认翻译应用",

      "guide.close.title": "准备好了吗？",
      "guide.close.sub":
        "在电脑安装 yeet-bridge、在 iPhone 加入公开 TestFlight 公测；遇到任何问题欢迎随时在 GitHub 提 Issue。",
      "guide.close.cta": "返回快速上手",
      "guide.close.issues": "前往 GitHub 反馈问题",
    },
  };

  let currentLang = "en";

  function applyLang(lang) {
    currentLang = lang === "zh" ? "zh" : "en";
    const dict = STRINGS[currentLang];
    document.documentElement.lang = currentLang === "zh" ? "zh-CN" : "en";

    document.querySelectorAll("[data-i18n]").forEach((el) => {
      const key = el.getAttribute("data-i18n");
      if (key && dict[key]) el.textContent = dict[key];
    });
    document.querySelectorAll("[data-i18n-html]").forEach((el) => {
      const key = el.getAttribute("data-i18n-html");
      if (key && dict[key]) el.innerHTML = dict[key];
    });
    document.querySelectorAll("[data-i18n-src]").forEach((img) => {
      const tmpl = img.getAttribute("data-i18n-src");
      if (tmpl) img.setAttribute("src", tmpl.replace("{lang}", currentLang));
    });

    const demoVideo = document.getElementById("demo-video");
    if (demoVideo) {
      const nextSrc = `assets/demo-${currentLang}.mp4`;
      const nextPoster = `assets/poster-${currentLang}.webp`;
      if (demoVideo.getAttribute("src") !== nextSrc) {
        const wasPlaying = !demoVideo.paused && !demoVideo.ended;
        demoVideo.setAttribute("poster", nextPoster);
        demoVideo.setAttribute("src", nextSrc);
        demoVideo.load();
        if (wasPlaying) demoVideo.play().catch(() => {});
      }
    }
    const pairImg = document.getElementById("pair-img");
    if (pairImg) pairImg.src = `assets/pair-${currentLang}.webp?v=3`;

    document.querySelectorAll(".lang-switch button").forEach((btn) => {
      btn.setAttribute("aria-pressed", String(btn.dataset.lang === currentLang));
    });

    if (TESTFLIGHT_URL) {
      ["hero-cta", "testflight-cta"].forEach((id) => {
        const a = document.getElementById(id);
        if (a) {
          a.href = TESTFLIGHT_URL;
          a.target = "_blank";
          a.rel = "noopener";
        }
      });
    }
  }

  // Sticky header border on scroll
  const header = document.getElementById("site-header");
  const onScroll = () => {
    if (header) header.classList.toggle("scrolled", window.scrollY > 8);
  };
  window.addEventListener("scroll", onScroll, { passive: true });
  onScroll();

  // Language switcher
  document.querySelectorAll(".lang-switch button").forEach((btn) => {
    btn.addEventListener("click", () => {
      const lang = btn.dataset.lang || "en";
      try {
        localStorage.setItem("yeet-lang", lang);
      } catch {}
      applyLang(lang);
    });
  });

  // Remote mode tabs (WAI-ARIA tablist)
  const tabs = Array.from(document.querySelectorAll(".mode-tab"));
  tabs.forEach((tab) => {
    tab.addEventListener("click", () => {
      tabs.forEach((t) => {
        const active = t === tab;
        t.setAttribute("aria-selected", String(active));
        const panel = document.getElementById(t.getAttribute("aria-controls") || "");
        if (panel) panel.hidden = !active;
      });
    });
  });

  // Copy command buttons
  document.querySelectorAll(".copy-btn").forEach((btn) => {
    btn.addEventListener("click", async () => {
      const target = document.getElementById(btn.dataset.copy || "");
      if (!target) return;
      try {
        await navigator.clipboard.writeText(target.textContent || "");
        btn.textContent = STRINGS[currentLang].copied;
        setTimeout(() => {
          btn.textContent = STRINGS[currentLang].copy;
        }, 1600);
      } catch {}
    });
  });

  // Initial language detection (URL ?lang= > saved preference > browser locale)
  const urlLang = new URLSearchParams(window.location.search).get("lang");
  let saved = null;
  try {
    saved = localStorage.getItem("yeet-lang");
  } catch {}
  const browserPref = (navigator.language || "").toLowerCase().startsWith("zh") ? "zh" : "en";
  applyLang(urlLang === "zh" || urlLang === "en" ? urlLang : saved || browserPref);

  // Looping tactile slingshot paper-ball launch animation on Hero logo (2.0s pause between launches)
  const slingSvg = document.getElementById("hero-slingshot");
  const reducedMotion = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  if (slingSvg && !reducedMotion) {
    const bandBack = document.getElementById("sling-band-back");
    const bandFront = document.getElementById("sling-band-front");
    const forkGroup = document.getElementById("sling-fork");
    const pouchGroup = document.getElementById("sling-pouch");
    const ballGroup = document.getElementById("sling-ball");
    const ticksGroup = document.getElementById("sling-ticks");
    const trailGroup = document.getElementById("sling-trail");
    const trailMain = document.getElementById("sling-trail-main");
    const trailSub = document.getElementById("sling-trail-sub");
    const burstGroup = document.getElementById("sling-burst");
    const sparks = [0, 1, 2, 3].map((i) => document.getElementById(`sling-spark-${i}`));
    const sparkSpecs = [
      { dx: 54, dy: -62, r: 5 },
      { dx: 82, dy: -28, r: 4.2 },
      { dx: 34, dy: -88, r: 3.8 },
      { dx: 96, dy: -66, r: 4.5 },
    ];

    const clamp01 = (v) => (v < 0 ? 0 : v > 1 ? 1 : v);
    const lerp = (a, b, t) => a + (b - a) * t;
    const smoothRange = (v, a, b) => clamp01((v - a) / (b - a));
    // Cubic ease-in-out with deliberate heavy pull curve
    const easePull = (x) => (x < 0.5 ? 2.2 * x * x * x + 0.12 * x : 1 - Math.pow(-2 * x + 2, 3) / 2);
    const easeOutQuad = (x) => 1 - (1 - x) * (1 - x);
    const easeOutCubic = (x) => 1 - Math.pow(1 - x, 3);
    const easeOutBack = (x) => {
      const c1 = 1.70158;
      const c3 = c1 + 1;
      return 1 + c3 * Math.pow(x - 1, 3) + c1 * Math.pow(x - 1, 2);
    };

    // Cycle choreography:
    //   0.00s - 0.30s: Paper ball pops softly into resting pouch
    //   0.30s - 1.95s: 1.65s rubber-band pull-back (fork flexes, straps thin, subtle tension tremor)
    //   1.95s - 2.15s: 0.20s peak-tension hold
    //   2.15s - 3.55s: RELEASE! Band snaps with harmonic twang; paper ball sails up-right on 1.15s arc
    //   3.55s - 5.55s: Exact 2.00s resting pause in the iconic Yeet logo pose before looping
    const BALL_IN_END = 0.30;
    const PULL_START = 0.30;
    const PULL_END = 1.95;
    const RELEASE_TIME = 2.15;
    const FLY_DURATION = 1.15;
    const SETTLE_END = 3.55;
    const PAUSE_DURATION = 2.0;
    const CYCLE_DURATION = SETTLE_END + PAUSE_DURATION; // 5.55s

    const REST_X = 282;
    const REST_Y = 170;
    const PULL_X = 24;
    const PULL_Y = 326;
    const PIVOT_X = 182;
    const PIVOT_Y = 265;

    function rotPt(px, py, deg) {
      const rad = (deg * Math.PI) / 180;
      const c = Math.cos(rad);
      const s = Math.sin(rad);
      return {
        x: PIVOT_X + (px - PIVOT_X) * c - (py - PIVOT_Y) * s,
        y: PIVOT_Y + (px - PIVOT_X) * s + (py - PIVOT_Y) * c,
      };
    }

    function renderSlingshot(t) {
      const inRest = t >= SETTLE_END;
      if (inRest) {
        // Snap crisply into exact resting Yeet icon geometry during the 2.0s pause
        bandBack.setAttribute("d", "M 110 92 Q 173 71 282 170");
        bandFront.setAttribute("d", "M 254 92 Q 333 113 282 170");
        bandBack.setAttribute("stroke", "var(--band)");
        bandFront.setAttribute("stroke", "var(--band)");
        bandBack.setAttribute("stroke-width", "14");
        bandFront.setAttribute("stroke-width", "14");
        forkGroup.setAttribute("transform", "");
        pouchGroup.setAttribute("transform", "translate(282, 170) rotate(-58)");
        ballGroup.setAttribute("opacity", "0");
        ticksGroup.setAttribute("opacity", "0");
        trailGroup.setAttribute("opacity", "0");
        burstGroup.setAttribute("opacity", "0");
        return;
      }

      const released = t >= RELEASE_TIME;
      const releaseT = Math.max(0, t - RELEASE_TIME);
      const pullProgress = easePull(smoothRange(t, PULL_START, PULL_END));

      // Damped harmonic elastic whip on release, smoothly blending to exact 0 by SETTLE_END
      const settleFade = released ? 1 - smoothRange(t, SETTLE_END - 0.18, SETTLE_END) : 1;
      const snapSpring = released ? Math.exp(-3.9 * releaseT) * Math.cos(14.5 * releaseT) * settleFade : 1;
      const tension = released ? snapSpring : pullProgress;

      // Subtle high-tension hand tremor right before release
      const tremorAmt = !released ? smoothRange(t, 1.45, PULL_END) : 0;
      const tremorX = tremorAmt * (Math.sin(t * 58) * 1.6 + Math.cos(t * 91) * 0.8);
      const tremorY = tremorAmt * (Math.cos(t * 64) * 1.4 + Math.sin(t * 83) * 0.7);

      const forwardX = tension < 0 ? -tension * 42 : 0;
      const forwardY = tension < 0 ? tension * 50 : 0;
      const clampedT = Math.max(-0.52, tension);

      const pouchX = REST_X + (PULL_X - REST_X) * clampedT + forwardX + tremorX;
      const pouchY = REST_Y + (PULL_Y - REST_Y) * clampedT + forwardY + tremorY;

      const forkRotate =
        -7.4 * Math.max(0, tension) +
        (released ? 4.0 * Math.exp(-4.6 * releaseT) * Math.sin(15.5 * releaseT) * settleFade : 0);

      const leftTip = rotPt(110, 92, forkRotate);
      const rightTip = rotPt(254, 92, forkRotate);

      const slack = Math.max(0, 1 - Math.abs(tension) * 1.65);
      const whipBow = released ? Math.exp(-4.5 * releaseT) * Math.sin(14.5 * releaseT) * 26 * settleFade : 0;
      const leftCtrlX = (leftTip.x + pouchX) / 2 - 23 * slack + whipBow;
      const leftCtrlY = (leftTip.y + pouchY) / 2 - 60 * slack - whipBow * 0.7;
      const rightCtrlX = (rightTip.x + pouchX) / 2 + 65 * slack + whipBow;
      const rightCtrlY = (rightTip.y + pouchY) / 2 - 18 * slack - whipBow * 0.7;

      const stretchAmt = Math.max(0, tension);
      const bandWidth = lerp(14, 9.5, stretchAmt);
      const bandStroke = stretchAmt > 0.38 ? "url(#heroBandStretched)" : "var(--band)";

      bandBack.setAttribute("d", `M ${leftTip.x.toFixed(1)} ${leftTip.y.toFixed(1)} Q ${leftCtrlX.toFixed(1)} ${leftCtrlY.toFixed(1)} ${pouchX.toFixed(1)} ${pouchY.toFixed(1)}`);
      bandFront.setAttribute("d", `M ${rightTip.x.toFixed(1)} ${rightTip.y.toFixed(1)} Q ${rightCtrlX.toFixed(1)} ${rightCtrlY.toFixed(1)} ${pouchX.toFixed(1)} ${pouchY.toFixed(1)}`);
      bandBack.setAttribute("stroke", bandStroke);
      bandFront.setAttribute("stroke", bandStroke);
      bandBack.setAttribute("stroke-width", bandWidth.toFixed(2));
      bandFront.setAttribute("stroke-width", bandWidth.toFixed(2));

      forkGroup.setAttribute("transform", `rotate(${forkRotate.toFixed(2)}, ${PIVOT_X}, ${PIVOT_Y})`);

      // Blend pouch angle smoothly from resting icon angle (-58 deg) to pull aim angle
      const aimDeg = (Math.atan2(128 - pouchY, 182 - pouchX) * 180) / Math.PI + 90;
      const angleBlend = clamp01(Math.abs(tension) * 2.4);
      const pouchDeg = lerp(-58, aimDeg, angleBlend);
      pouchGroup.setAttribute("transform", `translate(${pouchX.toFixed(1)}, ${pouchY.toFixed(1)}) rotate(${pouchDeg.toFixed(1)})`);

      // High-tension ticks near pouch
      const tickOpacity = !released ? smoothRange(t, 1.25, 1.90) * 0.85 : 0;
      ticksGroup.setAttribute("opacity", tickOpacity.toFixed(3));
      if (tickOpacity > 0.01) {
        ticksGroup.setAttribute("transform", `translate(${(pouchX - 36).toFixed(1)}, ${(pouchY + 24).toFixed(1)})`);
      }

      // Crumpled Paper Ball
      const ballIn = smoothRange(t, 0, BALL_IN_END);
      const ballAppear = ballIn < 1 ? easeOutBack(ballIn) : 1;
      const flyP = released ? easeOutQuad(smoothRange(t, RELEASE_TIME, RELEASE_TIME + FLY_DURATION)) : 0;

      const ballX = released ? lerp(PULL_X + 14, 520, flyP) : pouchX + 8 * (1 - stretchAmt * 0.35);
      const ballY = released
        ? lerp(PULL_Y - 12, -105, flyP) - Math.sin(flyP * Math.PI) * 105
        : pouchY - 6;

      let ballOpacity = ballIn;
      if (released) {
        ballOpacity = flyP < 0.72 ? 1 : 1 - smoothRange(flyP, 0.72, 1);
      }
      ballGroup.setAttribute("opacity", clamp01(ballOpacity).toFixed(3));
      if (ballOpacity > 0.01) {
        const popStretch = released
          ? flyP < 0.10
            ? lerp(1, 1.18, flyP / 0.10)
            : flyP < 0.28
              ? lerp(1.18, 1, (flyP - 0.10) / 0.18)
              : 1
          : 1;
        const baseScale = released ? lerp(1.18, 0.76, flyP) : 0.25 + 0.88 * ballAppear;
        const sx = baseScale * popStretch;
        const sy = baseScale / Math.sqrt(popStretch);
        const rot = released ? lerp(-18, 520, flyP) : -22 * stretchAmt + tremorX * 1.4;
        ballGroup.setAttribute(
          "transform",
          `translate(${ballX.toFixed(1)}, ${ballY.toFixed(1)}) rotate(${rot.toFixed(1)}) scale(${sx.toFixed(3)}, ${sy.toFixed(3)})`
        );
      }

      // Sweeping launch trail
      let trailOpacity = 0;
      if (released) {
        if (flyP < 0.12) trailOpacity = lerp(0, 0.82, flyP / 0.12);
        else if (flyP < 0.66) trailOpacity = lerp(0.82, 0.40, (flyP - 0.12) / 0.54);
        else trailOpacity = lerp(0.40, 0, (flyP - 0.66) / 0.34);
      }
      trailGroup.setAttribute("opacity", clamp01(trailOpacity).toFixed(3));
      if (trailOpacity > 0.01) {
        trailMain.setAttribute("d", `M ${PULL_X + 14} ${PULL_Y - 12} Q 225 78 ${ballX.toFixed(1)} ${ballY.toFixed(1)}`);
        trailSub.setAttribute("d", `M ${PULL_X + 24} ${PULL_Y + 4} Q 235 96 ${(ballX - 18).toFixed(1)} ${(ballY + 12).toFixed(1)}`);
      }

      // Release burst sparkles
      const burstP = released ? easeOutCubic(smoothRange(t, RELEASE_TIME, RELEASE_TIME + 0.52)) : 0;
      const burstOpacity = released ? (burstP < 0.2 ? burstP / 0.2 : 1 - (burstP - 0.2) / 0.8) : 0;
      burstGroup.setAttribute("opacity", clamp01(burstOpacity).toFixed(3));
      if (burstOpacity > 0.01) {
        sparks.forEach((el, idx) => {
          if (!el) return;
          const sp = sparkSpecs[idx];
          el.setAttribute("cx", (PULL_X + 22 + sp.dx * burstP).toFixed(1));
          el.setAttribute("cy", (PULL_Y - 12 + sp.dy * burstP).toFixed(1));
          el.setAttribute("r", (sp.r * (1 - burstP * 0.45)).toFixed(2));
        });
      }
    }

    // Optional query parameter ?t=<sec> lets automated checks capture exact animation frames;
    // normally starts with a gentle 0.6s beat then plays and loops with 2.0s pauses.
    const forcedT = parseFloat(new URLSearchParams(window.location.search).get("animt") || "");
    if (!Number.isNaN(forcedT)) {
      renderSlingshot(((forcedT % CYCLE_DURATION) + CYCLE_DURATION) % CYCLE_DURATION);
    } else {
      let elapsed = SETTLE_END + 1.25; // start with a short 0.75s resting beat before first launch
      let lastTs = 0;
      let rafId = 0;
      let visible = true;

      const tick = (ts) => {
        if (!visible || document.hidden) {
          lastTs = 0;
          rafId = 0;
          return;
        }
        if (lastTs) {
          const dt = Math.min(0.05, (ts - lastTs) / 1000);
          elapsed = (elapsed + dt) % CYCLE_DURATION;
        }
        lastTs = ts;
        renderSlingshot(elapsed);
        rafId = requestAnimationFrame(tick);
      };

      const start = () => {
        if (!rafId && visible && !document.hidden) {
          lastTs = 0;
          rafId = requestAnimationFrame(tick);
        }
      };

      if ("IntersectionObserver" in window) {
        const io = new IntersectionObserver(
          (entries) => {
            visible = Boolean(entries[0] && entries[0].isIntersecting);
            if (visible) start();
          },
          { threshold: 0.05 }
        );
        io.observe(slingSvg);
      }

      document.addEventListener("visibilitychange", () => {
        if (!document.hidden) start();
      });

      // Clicking the logo during the 2s pause immediately fires another launch
      slingSvg.addEventListener("click", () => {
        if (elapsed >= SETTLE_END) {
          elapsed = 0;
          start();
        }
      });

      start();
    }
  }
})();
