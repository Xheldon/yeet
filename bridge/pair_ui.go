package main

import (
	"encoding/base64"
	"encoding/json"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

func (s *BridgeServer) handlePairPage(w http.ResponseWriter, r *http.Request) {
	if !isLoopbackRemote(r.RemoteAddr) {
		http.Error(w, "Pairing page is only accessible from localhost (127.0.0.1).", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	payload, uri, ts := s.pairingPayload()
	pngBytes, err := qrcode.Encode(uri, qrcode.Medium, 280)
	if err != nil {
		http.Error(w, "Failed to render QR code", http.StatusInternalServerError)
		return
	}
	qrDataURI := "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes)

	s.mu.RLock()
	cfg := s.config
	s.mu.RUnlock()

	var relayStatus RelayStatus
	if s.relayClient != nil {
		relayStatus = s.relayClient.Status()
	}

	data := struct {
		HostName         string
		Port             int
		QRDataURI        template.URL
		PairURI          string
		Endpoints        []BridgeEndpoint
		CustomRemoteURL  string
		RelayURL         string
		RelaySecret      string
		RelayStatus      RelayStatus
		PairedDevices    []PairedDevice
		TailscaleRunning bool
		TailscaleDNS     string
		TailscaleHTTPS   string
	}{
		HostName:         cfg.HostName,
		Port:             s.port,
		QRDataURI:        template.URL(qrDataURI),
		PairURI:          uri,
		Endpoints:        payload.Endpoints,
		CustomRemoteURL:  cfg.CustomRemoteURL,
		RelayURL:         cfg.RelayURL,
		RelaySecret:      cfg.RelaySecret,
		RelayStatus:      relayStatus,
		PairedDevices:    cfg.PairedDevices,
		TailscaleRunning: ts.Available,
		TailscaleDNS:     ts.DNSName,
		TailscaleHTTPS:   ts.ServeHTTPS,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = pairPageTemplate.Execute(w, data)
}

func (s *BridgeServer) handlePairConfig(w http.ResponseWriter, r *http.Request) {
	if !isLoopbackRemote(r.RemoteAddr) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "localhost only"})
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	var req struct {
		HostName        *string `json:"hostName"`
		CustomRemoteURL *string `json:"customRemoteURL"`
		RelayURL        *string `json:"relayURL"`
		RelaySecret     *string `json:"relaySecret"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16*1024)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid json"})
		return
	}

	relayChanged := false
	s.mu.Lock()
	if req.HostName != nil {
		if h := strings.TrimSpace(*req.HostName); h != "" {
			s.config.HostName = h
		}
	}
	if req.CustomRemoteURL != nil {
		raw := strings.TrimSpace(*req.CustomRemoteURL)
		if raw != "" {
			u, err := url.Parse(raw)
			if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
				s.mu.Unlock()
				writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "Enter a valid http:// or https:// URL"})
				return
			}
			s.config.CustomRemoteURL = strings.TrimRight(raw, "/")
		} else {
			s.config.CustomRemoteURL = ""
		}
	}
	if req.RelayURL != nil {
		raw := strings.TrimSpace(*req.RelayURL)
		if raw != "" {
			u, err := url.Parse(raw)
			if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
				s.mu.Unlock()
				writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "Enter a valid https:// Cloudflare Relay URL"})
				return
			}
			clean := strings.TrimRight(raw, "/")
			if s.config.RelayURL != clean {
				s.config.RelayURL = clean
				relayChanged = true
			}
		} else if s.config.RelayURL != "" {
			s.config.RelayURL = ""
			relayChanged = true
		}
	}
	if req.RelaySecret != nil {
		clean := strings.TrimSpace(*req.RelaySecret)
		if s.config.RelaySecret != clean {
			s.config.RelaySecret = clean
			relayChanged = true
		}
	}
	_ = s.saveConfigLocked()
	s.mu.Unlock()

	if relayChanged && s.relayClient != nil {
		s.relayClient.Reload()
	}

	_, uri, _ := s.pairingPayload()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "pairURI": uri})
}

func (s *BridgeServer) handlePairStatus(w http.ResponseWriter, r *http.Request) {
	if !isLoopbackRemote(r.RemoteAddr) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "localhost only"})
		return
	}
	s.mu.RLock()
	devices := append([]PairedDevice(nil), s.config.PairedDevices...)
	s.mu.RUnlock()
	var relayStatus RelayStatus
	if s.relayClient != nil {
		relayStatus = s.relayClient.Status()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":            true,
		"pairedDevices": devices,
		"relayStatus":   relayStatus,
	})
}

var pairPageTemplate = template.Must(template.New("pair").Parse(`<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8" />
<meta name="viewport" content="width=device-width,initial-scale=1" />
<title>Yeet · Antigravity 配对</title>
<style>
  :root { color-scheme: light dark; --bg: #f6f6f7; --card: #ffffff; --fg: #141416; --muted: #666a73; --border: rgba(0,0,0,0.09); --accent: #0071e3; --ok: #1f8a4c; }
  @media (prefers-color-scheme: dark) { :root { --bg: #121214; --card: #1c1c1f; --fg: #f3f4f6; --muted: #9ca3af; --border: rgba(255,255,255,0.1); --accent: #3b9eff; --ok: #34c77b; } }
  body { margin: 0; font-family: -apple-system, BlinkMacSystemFont, "SF Pro Text", "Segoe UI", sans-serif; background: var(--bg); color: var(--fg); display: flex; justify-content: center; padding: 32px 16px; }
  .card { width: 100%; max-width: 560px; background: var(--card); border: 1px solid var(--border); border-radius: 18px; padding: 28px; box-sizing: border-box; box-shadow: 0 8px 30px rgba(0,0,0,0.06); }
  h1 { margin: 0 0 6px; font-size: 20px; font-weight: 650; }
  .sub { margin: 0 0 20px; color: var(--muted); font-size: 14px; line-height: 1.5; }
  .qr-wrap { display: flex; flex-direction: column; align-items: center; background: #fff; border-radius: 14px; padding: 18px; border: 1px solid var(--border); margin-bottom: 18px; }
  .qr-wrap img { width: 240px; height: 240px; display: block; image-rendering: pixelated; }
  .status { font-size: 13px; padding: 10px 12px; border-radius: 10px; background: rgba(0,113,227,0.08); color: var(--accent); margin-bottom: 18px; }
  .status.ok { background: rgba(31,138,76,0.12); color: var(--ok); }
  .section { margin-top: 18px; padding-top: 16px; border-top: 1px solid var(--border); }
  .label { font-size: 12px; font-weight: 600; color: var(--muted); text-transform: uppercase; letter-spacing: 0.04em; margin-bottom: 8px; }
  .ep { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 12.5px; padding: 6px 10px; border-radius: 8px; background: var(--bg); margin-bottom: 6px; display: flex; justify-content: space-between; gap: 8px; word-break: break-all; }
  .tag { color: var(--muted); flex-shrink: 0; }
  .row { display: flex; gap: 8px; margin-top: 8px; }
  input { flex: 1; padding: 9px 11px; border-radius: 9px; border: 1px solid var(--border); background: var(--bg); color: var(--fg); font-size: 13.5px; }
  button { padding: 9px 14px; border-radius: 9px; border: none; background: var(--accent); color: #fff; font-size: 13.5px; font-weight: 600; cursor: pointer; }
  button.secondary { background: transparent; color: var(--accent); border: 1px solid var(--border); }
  .hint { font-size: 12.5px; color: var(--muted); margin-top: 8px; line-height: 1.5; }
  code { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 12px; background: var(--bg); padding: 2px 6px; border-radius: 5px; }
</style>
</head>
<body>
<div class="card">
  <h1>Yeet · Antigravity 配对</h1>
  <p class="sub">打开 iPhone Yeet → 设置 → 模型与设备管理 → 扫码连接电脑，即可将划选内容、文章或截图直接派发到此电脑（<strong>{{.HostName}}</strong>）。</p>

  <div id="statusBox" class="status {{if .PairedDevices}}ok{{end}}">
    {{if .PairedDevices}}已配对设备：{{range $i, $d := .PairedDevices}}{{if $i}}、{{end}}{{$d.DeviceName}}{{end}}{{else}}等待 iPhone Yeet 扫码连接…{{end}}
  </div>

  <div class="qr-wrap">
    <img src="{{.QRDataURI}}" alt="Pairing QR Code" />
  </div>

  <div class="row" style="justify-content:center; margin-top:0;">
    <button class="secondary" onclick="copyPairCode()">复制配对码（无相机/模拟器可用）</button>
  </div>

  <div class="section">
    <div class="label">自动探测到的连接地址</div>
    {{range .Endpoints}}
    <div class="ep"><span>{{.URL}}</span><span class="tag">{{.Label}}</span></div>
    {{end}}
    {{if and .TailscaleRunning (eq .TailscaleHTTPS "")}}
    <p class="hint">检测到已运行 Tailscale（<code>{{.TailscaleDNS}}</code>）。在终端运行 <code>tailscale serve --bg {{.Port}}</code> 即可自动获得有效 HTTPS 跨网地址，运行后刷新本页二维码即可包含。</p>
    {{end}}
  </div>

  <div class="section">
    <div class="label">推荐：Cloudflare 私有中继（$0 免费，不与小火箭 / VPN 冲突）</div>
    <div id="relayBadge" class="status {{if eq .RelayStatus.State "connected"}}ok{{end}}" style="margin-bottom:10px; {{if eq .RelayStatus.State "disabled"}}display:none;{{end}}">
      {{if eq .RelayStatus.State "connected"}}Cloudflare 中继已连接{{else if eq .RelayStatus.State "connecting"}}正在连接 Cloudflare 中继…{{else if eq .RelayStatus.State "error"}}中继连接异常：{{.RelayStatus.LastError}}{{end}}
    </div>
    <div class="row">
      <input id="relayURL" type="url" placeholder="https://yeet-relay.xxx.workers.dev" value="{{.RelayURL}}" />
      <button onclick="saveConfig()">保存并连接</button>
    </div>
    <div class="row">
      <input id="relaySecret" type="password" placeholder="中继密钥 RELAY_SECRET（默认留空，可选）" value="{{.RelaySecret}}" />
    </div>
    <p class="hint">没有中继地址？前往开源仓库 <a href="https://github.com/Xheldon/yeet/tree/main/relay" target="_blank" rel="noopener" style="color:var(--accent);">yeet/relay</a> 点击「Deploy to Cloudflare」，1 分钟免费部署到自己的 CF 账号（无需绑卡、无需买域名），然后粘贴生成的 <code>*.workers.dev</code> 地址即可。</p>
  </div>

  <div class="section">
    <div class="label">可选：其他自定义跨网地址（Tailscale HTTPS / Surge Ponte / 反代）</div>
    <div class="row">
      <input id="customURL" type="url" placeholder="https://my-mac.tailxxxx.ts.net" value="{{.CustomRemoteURL}}" />
      <button class="secondary" onclick="saveConfig()">保存</button>
    </div>
    <p class="hint">同局域网默认 Bonjour 零配置直连；此页仅本机 <code>127.0.0.1</code> 可访问。</p>
  </div>
</div>
<script>
const pairURI = {{printf "%q" .PairURI}};
function copyPairCode() {
  navigator.clipboard.writeText(pairURI).then(() => alert("已复制配对码，可在 Yeet 中粘贴导入。"));
}
async function saveConfig() {
  const customRemoteURL = document.getElementById("customURL").value.trim();
  const relayURL = document.getElementById("relayURL").value.trim();
  const relaySecret = document.getElementById("relaySecret").value.trim();
  const res = await fetch("/pair/config", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ customRemoteURL, relayURL, relaySecret })
  });
  const data = await res.json();
  if (!data.ok) { alert(data.error || "保存失败"); return; }
  location.reload();
}
setInterval(async () => {
  try {
    const res = await fetch("/pair/status");
    const data = await res.json();
    if (data.ok && data.pairedDevices && data.pairedDevices.length > 0) {
      const box = document.getElementById("statusBox");
      box.classList.add("ok");
      box.textContent = "已配对设备：" + data.pairedDevices.map(d => d.deviceName).join("、");
    }
    if (data.ok && data.relayStatus) {
      const badge = document.getElementById("relayBadge");
      const st = data.relayStatus;
      if (st.state === "disabled") {
        badge.style.display = "none";
      } else {
        badge.style.display = "block";
        badge.classList.toggle("ok", st.state === "connected");
        if (st.state === "connected") {
          badge.textContent = "Cloudflare 中继已连接";
        } else if (st.state === "connecting") {
          badge.textContent = "正在连接 Cloudflare 中继…";
        } else {
          badge.textContent = "中继连接异常：" + (st.lastError || "请检查地址与网络");
        }
      }
    }
  } catch (_) {}
}, 2500);
</script>
</body>
</html>`))
