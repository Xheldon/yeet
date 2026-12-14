package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

type BridgeEndpoint struct {
	Kind  string `json:"kind"`  // "tailscaleHTTPS" | "customHTTPS" | "tailscaleHTTP" | "lan" | "loopback"
	URL   string `json:"url"`
	Label string `json:"label,omitempty"`
}

type PairingPayload struct {
	Version      int              `json:"version"`
	Provider     string           `json:"provider"`
	ConnectionID string           `json:"connectionID"`
	HostName     string           `json:"hostName"`
	Token        string           `json:"token"`
	Endpoints    []BridgeEndpoint `json:"endpoints"`
	BonjourName  string           `json:"bonjourName,omitempty"`
}

type PairedDevice struct {
	DeviceName string `json:"deviceName"`
	PairedAt   string `json:"pairedAt"`
}

type BridgeConfig struct {
	ConnectionID    string         `json:"connectionID"`
	HostName        string         `json:"hostName"`
	CustomRemoteURL string         `json:"customRemoteURL,omitempty"`
	RelayURL        string         `json:"relayURL,omitempty"`
	RelaySecret     string         `json:"relaySecret,omitempty"`
	PairedDevices   []PairedDevice `json:"pairedDevices,omitempty"`
}

type AgyProject struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Folders []string `json:"folders"`
}

type AgyConversationSummary struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	ProjectID  string `json:"projectId,omitempty"`
	RunState   string `json:"runState,omitempty"`
	UpdateTime string `json:"updateTime,omitempty"`
}

type BridgeServer struct {
	host       string
	port       int
	dataDir    string
	projectsDir string
	token      string

	mu     sync.RWMutex
	config BridgeConfig

	httpClient       *http.Client
	bonjourCmd       *exec.Cmd
	relayClient      *RelayClient
	cleanupMu        sync.Mutex
	lastInboxCleanup time.Time
}

func defaultDataDir() string {
	if v := strings.TrimSpace(os.Getenv("ANTIGRAVITY_EXECUTABLE_DATA_DIR")); v != "" {
		return v
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".gemini", "antigravity", "sidecar_data", "yeet-bridge", "http-server", "data")
}

func defaultProjectsDir() string {
	if v := strings.TrimSpace(os.Getenv("AGY_PROJECTS_DIR")); v != "" {
		return v
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".gemini", "config", "projects")
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func newUUIDv4() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func NewBridgeServer(host string, port int, dataDir, projectsDir string) (*BridgeServer, error) {
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, err
	}
	s := &BridgeServer{
		host:        host,
		port:        port,
		dataDir:     dataDir,
		projectsDir: projectsDir,
		httpClient:  &http.Client{Timeout: 20 * time.Second},
	}
	token, err := s.ensureToken()
	if err != nil {
		return nil, err
	}
	s.token = token
	if err := s.loadOrInitConfig(); err != nil {
		return nil, err
	}
	s.relayClient = NewRelayClient(s)
	return s, nil
}

func (s *BridgeServer) ensureToken() (string, error) {
	if v := strings.TrimSpace(os.Getenv("YEET_BRIDGE_TOKEN")); v != "" {
		return v, nil
	}
	tokenPath := filepath.Join(s.dataDir, "auth_token")
	if raw, err := os.ReadFile(tokenPath); err == nil {
		if tok := strings.TrimSpace(string(raw)); tok != "" {
			return tok, nil
		}
	}
	tok := randomHex(32)
	if err := os.WriteFile(tokenPath, []byte(tok+"\n"), 0o600); err != nil {
		return "", err
	}
	return tok, nil
}

func (s *BridgeServer) configPath() string {
	return filepath.Join(s.dataDir, "bridge_config.json")
}

func (s *BridgeServer) loadOrInitConfig() error {
	hostname, _ := os.Hostname()
	hostname = strings.TrimSuffix(strings.TrimSpace(hostname), ".local")
	if hostname == "" {
		hostname = "My Computer"
	}
	if raw, err := os.ReadFile(s.configPath()); err == nil {
		var cfg BridgeConfig
		if json.Unmarshal(raw, &cfg) == nil && cfg.ConnectionID != "" {
			if cfg.HostName == "" {
				cfg.HostName = hostname
			}
			s.config = cfg
			return nil
		}
	}
	s.config = BridgeConfig{
		ConnectionID: newUUIDv4(),
		HostName:     hostname,
	}
	return s.saveConfigLocked()
}

func (s *BridgeServer) saveConfigLocked() error {
	data, err := json.MarshalIndent(s.config, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.configPath(), append(data, '\n'), 0o600)
}

func (s *BridgeServer) backendCapabilities() map[string]any {
	lsAddr := strings.TrimSpace(os.Getenv("ANTIGRAVITY_LS_ADDRESS"))
	csrf := strings.TrimSpace(os.Getenv("ANTIGRAVITY_CSRF_TOKEN"))
	agentapiPath, _ := exec.LookPath("agentapi")
	defaultProjectID := strings.TrimSpace(os.Getenv("ANTIGRAVITY_PROJECT_ID"))

	mode := "unavailable"
	if lsAddr != "" && csrf != "" {
		mode = "conversation_service"
	} else if agentapiPath != "" {
		mode = "agentapi"
	}
	return map[string]any{
		"mode":                   mode,
		"has_ls_address":         lsAddr != "",
		"has_csrf_token":         csrf != "",
		"has_agentapi":           agentapiPath != "",
		"has_default_project_id": defaultProjectID != "",
	}
}

func isVirtualOrTunnelInterface(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	prefixes := []string{
		"utun", "tun", "tap", "bridge", "vmenet", "vmnet",
		"docker", "br-", "veth", "vboxnet", "awdl", "llw", "anpi", "ap",
	}
	for _, p := range prefixes {
		if strings.HasPrefix(lower, p) {
			return true
		}
	}
	return false
}

func detectLANIPs() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var ips []string
	seen := map[string]bool{}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagPointToPoint != 0 {
			continue
		}
		if isVirtualOrTunnelInterface(iface.Name) {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipNet.IP.To4()
			if ip4 == nil || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() {
				continue
			}
			// Skip Tailscale CGNAT range here; detected separately as Tailscale.
			if ip4[0] == 100 && ip4[1] >= 64 && ip4[1] <= 127 {
				continue
			}
			// Skip RFC 2544 benchmark / Surge Enhanced Mode Fake-IP range (198.18.0.0/15).
			if ip4[0] == 198 && (ip4[1] == 18 || ip4[1] == 19) {
				continue
			}
			str := ip4.String()
			if !seen[str] {
				seen[str] = true
				ips = append(ips, str)
			}
		}
	}
	return ips
}

type tailscaleInfo struct {
	Available    bool
	DNSName      string
	IPv4         string
	ServeHTTPS   string
}

func detectTailscale(port int) tailscaleInfo {
	var info tailscaleInfo
	tsBin, err := exec.LookPath("tailscale")
	if err != nil {
		// macOS App Store / standalone Tailscale CLI location
		if _, statErr := os.Stat("/Applications/Tailscale.app/Contents/MacOS/Tailscale"); statErr == nil {
			tsBin = "/Applications/Tailscale.app/Contents/MacOS/Tailscale"
		} else {
			return info
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, tsBin, "status", "--json").Output()
	if err != nil {
		return info
	}
	var parsed struct {
		BackendState string `json:"BackendState"`
		Self         struct {
			DNSName      string   `json:"DNSName"`
			TailscaleIPs []string `json:"TailscaleIPs"`
		} `json:"Self"`
	}
	if json.Unmarshal(out, &parsed) != nil || parsed.BackendState != "Running" {
		return info
	}
	info.Available = true
	info.DNSName = strings.TrimSuffix(strings.TrimSpace(parsed.Self.DNSName), ".")
	for _, ip := range parsed.Self.TailscaleIPs {
		if parsedIP := net.ParseIP(ip); parsedIP != nil && parsedIP.To4() != nil {
			info.IPv4 = ip
			break
		}
	}

	// Check if `tailscale serve` is already proxying this port over HTTPS.
	ctx2, cancel2 := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel2()
	serveOut, err := exec.CommandContext(ctx2, tsBin, "serve", "status", "--json").Output()
	if err == nil && info.DNSName != "" {
		portSuffix := fmt.Sprintf(":%d", port)
		if strings.Contains(string(serveOut), portSuffix) {
			info.ServeHTTPS = "https://" + info.DNSName
		}
	}
	return info
}

func (s *BridgeServer) buildEndpoints() ([]BridgeEndpoint, tailscaleInfo) {
	s.mu.RLock()
	customURL := strings.TrimRight(strings.TrimSpace(s.config.CustomRemoteURL), "/")
	relayURL := strings.TrimRight(strings.TrimSpace(s.config.RelayURL), "/")
	connID := s.config.ConnectionID
	s.mu.RUnlock()

	ts := detectTailscale(s.port)
	var endpoints []BridgeEndpoint
	seen := map[string]bool{}
	add := func(kind, rawURL, label string) {
		u := strings.TrimRight(strings.TrimSpace(rawURL), "/")
		if u == "" || seen[u] {
			return
		}
		seen[u] = true
		endpoints = append(endpoints, BridgeEndpoint{Kind: kind, URL: u, Label: label})
	}

	if relayURL != "" && connID != "" {
		add("customHTTPS", buildRelayBridgeHTTPURL(relayURL, connID), "Cloudflare Relay")
	}
	if customURL != "" {
		add("customHTTPS", customURL, "Custom Remote")
	}
	if ts.ServeHTTPS != "" {
		add("tailscaleHTTPS", ts.ServeHTTPS, "Tailscale HTTPS")
	}
	if ts.IPv4 != "" {
		add("tailscaleHTTP", fmt.Sprintf("http://%s:%d", ts.IPv4, s.port), "Tailscale")
	}
	for _, ip := range detectLANIPs() {
		add("lan", fmt.Sprintf("http://%s:%d", ip, s.port), "LAN")
	}
	add("loopback", fmt.Sprintf("http://127.0.0.1:%d", s.port), "Local")
	return endpoints, ts
}

func (s *BridgeServer) pairingPayload() (PairingPayload, string, tailscaleInfo) {
	endpoints, ts := s.buildEndpoints()
	s.mu.RLock()
	cfg := s.config
	s.mu.RUnlock()

	payload := PairingPayload{
		Version:      1,
		Provider:     "antigravity",
		ConnectionID: cfg.ConnectionID,
		HostName:     cfg.HostName,
		Token:        s.token,
		Endpoints:    endpoints,
		BonjourName:  cfg.HostName,
	}
	raw, _ := json.Marshal(payload)
	encoded := base64.RawURLEncoding.EncodeToString(raw)
	uri := "yeet://v1?data=" + encoded
	return payload, uri, ts
}

func (s *BridgeServer) listProjects() []AgyProject {
	entries, err := os.ReadDir(s.projectsDir)
	if err != nil {
		return []AgyProject{}
	}
	var projects []AgyProject
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(s.projectsDir, entry.Name()))
		if err != nil {
			continue
		}
		var doc struct {
			ID               string `json:"id"`
			Name             string `json:"name"`
			ProjectResources struct {
				Resources []struct {
					FolderURI string `json:"folderUri"`
					GitFolder *struct {
						FolderURI string `json:"folderUri"`
					} `json:"gitFolder"`
				} `json:"resources"`
			} `json:"projectResources"`
		}
		if json.Unmarshal(raw, &doc) != nil {
			continue
		}
		pid := strings.TrimSpace(doc.ID)
		if pid == "" {
			pid = strings.TrimSuffix(entry.Name(), ".json")
		}
		name := strings.TrimSpace(doc.Name)
		if name == "" {
			name = pid
		}
		folders := []string{}
		for _, res := range doc.ProjectResources.Resources {
			uri := res.FolderURI
			if uri == "" && res.GitFolder != nil {
				uri = res.GitFolder.FolderURI
			}
			if uri == "" {
				continue
			}
			if strings.HasPrefix(uri, "file://") {
				if unescaped, err := url.PathUnescape(strings.TrimPrefix(uri, "file://")); err == nil {
					folders = append(folders, unescaped)
				} else {
					folders = append(folders, strings.TrimPrefix(uri, "file://"))
				}
			} else {
				folders = append(folders, uri)
			}
		}
		projects = append(projects, AgyProject{ID: pid, Name: name, Folders: folders})
	}
	sort.Slice(projects, func(i, j int) bool {
		if (projects[i].ID == "default-cli-project") != (projects[j].ID == "default-cli-project") {
			return projects[j].ID == "default-cli-project"
		}
		return strings.ToLower(projects[i].Name) < strings.ToLower(projects[j].Name)
	})
	return projects
}

func (s *BridgeServer) resolveProjectID(raw string) string {
	target := strings.TrimSpace(raw)
	if target == "" {
		return ""
	}
	lower := strings.ToLower(target)
	for _, p := range s.listProjects() {
		if p.ID == target || strings.ToLower(p.Name) == lower {
			return p.ID
		}
	}
	return target
}

func (s *BridgeServer) callConversationService(method string, payload map[string]any) (int, map[string]any, error) {
	lsAddr := strings.TrimSpace(os.Getenv("ANTIGRAVITY_LS_ADDRESS"))
	csrf := strings.TrimSpace(os.Getenv("ANTIGRAVITY_CSRF_TOKEN"))
	if lsAddr == "" || csrf == "" {
		return http.StatusServiceUnavailable, nil, errors.New("ConversationService credentials not present in sidecar environment")
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return http.StatusInternalServerError, nil, err
	}
	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("http://%s/product.v1.ConversationService/%s", lsAddr, method), bytes.NewReader(bodyBytes))
	if err != nil {
		return http.StatusInternalServerError, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Connect-Protocol-Version", "1")
	req.Header.Set("x-antigravity-csrf-token", csrf)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return http.StatusBadGateway, nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	result := map[string]any{}
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, &result); err != nil {
			result["raw"] = string(raw)
		}
	}
	return resp.StatusCode, result, nil
}

func isLoopbackRemote(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

func (s *BridgeServer) checkAuth(w http.ResponseWriter, r *http.Request) bool {
	auth := r.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "Bearer ") {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "Missing Bearer token"})
		return false
	}
	provided := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
	if subtle.ConstantTimeCompare([]byte(provided), []byte(s.token)) != 1 {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "Invalid Bearer token"})
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		http.Error(w, "encode error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

func (s *BridgeServer) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealthz)
	mux.HandleFunc("/pair", s.handlePairPage)
	mux.HandleFunc("/pair/config", s.handlePairConfig)
	mux.HandleFunc("/pair/status", s.handlePairStatus)
	mux.HandleFunc("/v1/pair/confirm", s.handlePairConfirm)
	mux.HandleFunc("/v1/attachments", s.handleAttachments)
	mux.HandleFunc("/v1/projects", s.handleProjects)
	mux.HandleFunc("/v1/conversations", s.handleConversations)
	mux.HandleFunc("/v1/conversations/", s.handleConversationSubroutes)
	return mux
}

func (s *BridgeServer) handleHealthz(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	resp := s.backendCapabilities()
	resp["ok"] = true
	resp["version"] = "0.2.1"
	s.mu.RLock()
	resp["hostName"] = s.config.HostName
	resp["connectionID"] = s.config.ConnectionID
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, resp)
}

func (s *BridgeServer) handlePairConfirm(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	if !s.checkAuth(w, r) {
		return
	}
	var req struct {
		DeviceName string `json:"deviceName"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 16*1024)).Decode(&req)
	name := strings.TrimSpace(req.DeviceName)
	if name == "" {
		name = "Yeet Client"
	}
	now := time.Now().UTC().Format(time.RFC3339)

	s.mu.Lock()
	updated := false
	for i := range s.config.PairedDevices {
		if s.config.PairedDevices[i].DeviceName == name {
			s.config.PairedDevices[i].PairedAt = now
			updated = true
			break
		}
	}
	if !updated {
		s.config.PairedDevices = append(s.config.PairedDevices, PairedDevice{DeviceName: name, PairedAt: now})
	}
	_ = s.saveConfigLocked()
	hostName := s.config.HostName
	connID := s.config.ConnectionID
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"connectionID": connID,
		"hostName":     hostName,
		"pairedAt":     now,
	})
}

const (
	maxAttachmentBytes      = 20 * 1024 * 1024 // 20 MB
	defaultInboxRetention   = 14 * 24 * time.Hour
	inboxCleanupInterval    = 24 * time.Hour
	inboxCleanupCheckPeriod = 1 * time.Hour
)

func inboxRetention() time.Duration {
	if raw := strings.TrimSpace(os.Getenv("YEET_BRIDGE_INBOX_TTL_DAYS")); raw != "" {
		if days, err := strconv.Atoi(raw); err == nil {
			if days <= 0 {
				return 0
			}
			return time.Duration(days) * 24 * time.Hour
		}
	}
	return defaultInboxRetention
}

func sanitizeFilename(name string) string {
	base := filepath.Base(strings.TrimSpace(name))
	if base == "" || base == "." || base == "/" {
		return "attachment.bin"
	}
	var b strings.Builder
	for _, r := range base {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9',
			r == '.', r == '-', r == '_', r > 127:
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	out := strings.Trim(b.String(), "._")
	if out == "" {
		return "attachment.bin"
	}
	if len(out) > 96 {
		ext := filepath.Ext(out)
		if len(ext) > 16 {
			ext = ""
		}
		out = out[:96-len(ext)] + ext
	}
	return out
}

func (s *BridgeServer) inboxDir() string {
	return filepath.Join(s.dataDir, "inbox")
}

// cleanExpiredInbox deletes regular files directly inside inbox/ whose modification
// time is older than maxAge (measured against wall-clock time). Directories and symlinks are ignored.
func (s *BridgeServer) cleanExpiredInbox(now time.Time, maxAge time.Duration) int {
	wallNow := now.Round(0)
	s.cleanupMu.Lock()
	s.lastInboxCleanup = wallNow
	s.cleanupMu.Unlock()

	if maxAge <= 0 {
		return 0
	}
	dir := s.inboxDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	removed := 0
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if wallNow.Sub(info.ModTime().Round(0)) > maxAge {
			if err := os.Remove(filepath.Join(dir, entry.Name())); err == nil {
				removed++
			}
		}
	}
	if removed > 0 {
		log.Printf("[yeet-bridge] Cleaned %d expired inbox attachment(s) older than %d days", removed, int(maxAge/(24*time.Hour)))
	}
	return removed
}

func (s *BridgeServer) maybeCleanInboxIfDue(now time.Time, maxAge time.Duration) {
	if maxAge <= 0 {
		return
	}
	wallNow := now.Round(0)
	s.cleanupMu.Lock()
	due := s.lastInboxCleanup.IsZero() || wallNow.Sub(s.lastInboxCleanup) >= inboxCleanupInterval
	s.cleanupMu.Unlock()
	if due {
		s.cleanExpiredInbox(wallNow, maxAge)
	}
}

func (s *BridgeServer) startInboxCleaner(ctx context.Context, maxAge time.Duration) {
	if maxAge <= 0 {
		return
	}
	s.cleanExpiredInbox(time.Now(), maxAge)
	go func() {
		// Poll wall-clock every hour so laptop lid-close sleep (which pauses Go's monotonic ticker)
		// still triggers the daily 24h cleanup promptly after wake.
		ticker := time.NewTicker(inboxCleanupCheckPeriod)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.maybeCleanInboxIfDue(time.Now(), maxAge)
			}
		}
	}()
}

func (s *BridgeServer) validateAttachmentPaths(paths []string) []string {
	inboxAbs, err := filepath.Abs(s.inboxDir())
	if err != nil {
		return nil
	}
	prefix := inboxAbs + string(os.PathSeparator)
	var valid []string
	seen := map[string]bool{}
	for _, p := range paths {
		clean, err := filepath.Abs(strings.TrimSpace(p))
		if err != nil || !strings.HasPrefix(clean, prefix) || seen[clean] {
			continue
		}
		if st, err := os.Stat(clean); err == nil && !st.IsDir() {
			seen[clean] = true
			valid = append(valid, clean)
		}
	}
	return valid
}

func appendAttachmentsToPrompt(prompt string, paths []string) string {
	if len(paths) == 0 {
		return prompt
	}
	var b strings.Builder
	b.WriteString(prompt)
	b.WriteString("\n\n[Attached files saved locally — read with read_file]\n")
	for _, p := range paths {
		b.WriteString("- ")
		b.WriteString(p)
		b.WriteByte('\n')
	}
	return strings.TrimRight(b.String(), "\n")
}

func (s *BridgeServer) handleAttachments(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	if !s.checkAuth(w, r) {
		return
	}

	var (
		filename string
		mimeType string
		rawData  []byte
	)
	contentType := strings.ToLower(r.Header.Get("Content-Type"))
	if strings.HasPrefix(contentType, "multipart/form-data") {
		r.Body = http.MaxBytesReader(w, r.Body, maxAttachmentBytes+1024*1024)
		if err := r.ParseMultipartForm(4 * 1024 * 1024); err != nil {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]any{"ok": false, "error": "Attachment too large or invalid multipart"})
			return
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "Missing multipart 'file' field"})
			return
		}
		defer file.Close()
		data, err := io.ReadAll(io.LimitReader(file, maxAttachmentBytes+1))
		if err != nil || len(data) > maxAttachmentBytes {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]any{"ok": false, "error": "Attachment exceeds 20 MB limit"})
			return
		}
		rawData = data
		filename = header.Filename
		mimeType = r.FormValue("mimeType")
		if mimeType == "" {
			mimeType = header.Header.Get("Content-Type")
		}
	} else {
		var body struct {
			Filename   string `json:"filename"`
			MimeType   string `json:"mimeType"`
			DataBase64 string `json:"dataBase64"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, maxAttachmentBytes*4/3+65536)).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "Invalid JSON body"})
			return
		}
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(body.DataBase64))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "Invalid base64 payload"})
			return
		}
		if len(decoded) == 0 || len(decoded) > maxAttachmentBytes {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]any{"ok": false, "error": "Attachment empty or exceeds 20 MB limit"})
			return
		}
		rawData = decoded
		filename = body.Filename
		mimeType = body.MimeType
	}

	if len(rawData) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "Empty attachment"})
		return
	}
	if mimeType == "" {
		mimeType = http.DetectContentType(rawData)
	}
	if err := os.MkdirAll(s.inboxDir(), 0o700); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	safeName := sanitizeFilename(filename)
	stamp := time.Now().Format("20060102-150405")
	savedName := fmt.Sprintf("%s-%s-%s", stamp, randomHex(4), safeName)
	destPath := filepath.Join(s.inboxDir(), savedName)
	if err := os.WriteFile(destPath, rawData, 0o600); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	absPath, _ := filepath.Abs(destPath)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"path":     absPath,
		"filename": safeName,
		"size":     len(rawData),
		"mimeType": mimeType,
	})
	go s.maybeCleanInboxIfDue(time.Now(), inboxRetention())
}

func (s *BridgeServer) handleProjects(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	if !s.checkAuth(w, r) {
		return
	}
	projects := s.listProjects()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":               true,
		"projects":         projects,
		"defaultProjectId": strings.TrimSpace(os.Getenv("ANTIGRAVITY_PROJECT_ID")),
	})
}

func (s *BridgeServer) handleConversations(w http.ResponseWriter, r *http.Request) {
	if !s.checkAuth(w, r) {
		return
	}
	switch r.Method {
	case http.MethodGet:
		pageSize := 30
		if raw := r.URL.Query().Get("pageSize"); raw != "" {
			if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 100 {
				pageSize = n
			}
		}
		payload := map[string]any{
			"pageSize":        pageSize,
			"includeArchived": strings.EqualFold(r.URL.Query().Get("includeArchived"), "true"),
		}
		if pid := strings.TrimSpace(r.URL.Query().Get("projectId")); pid != "" {
			payload["projectId"] = pid
		}
		status, data, err := s.callConversationService("ListConversations", payload)
		if err != nil {
			writeJSON(w, status, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		if status != http.StatusOK {
			writeJSON(w, status, map[string]any{"ok": false, "detail": data})
			return
		}
		summaries := extractConversationSummaries(data)
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":            true,
			"conversations": summaries,
		})

	case http.MethodPost:
		var body struct {
			Prompt          string   `json:"prompt"`
			ProjectID       string   `json:"projectId"`
			Project         string   `json:"project"`
			Title           string   `json:"title"`
			Model           string   `json:"model"`
			Tags            []string `json:"tags"`
			AttachmentPaths []string `json:"attachmentPaths"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 2*1024*1024)).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "Invalid JSON body"})
			return
		}
		validAttachments := s.validateAttachmentPaths(body.AttachmentPaths)
		prompt := strings.TrimSpace(body.Prompt)
		if prompt == "" && len(validAttachments) == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "Field 'prompt' is required"})
			return
		}
		if prompt == "" {
			prompt = "Please review the attached file(s)."
		}
		prompt = appendAttachmentsToPrompt(prompt, validAttachments)
		projectID := strings.TrimSpace(body.ProjectID)
		if projectID == "" && strings.TrimSpace(body.Project) != "" {
			projectID = s.resolveProjectID(body.Project)
		}
		if projectID == "" {
			projectID = strings.TrimSpace(os.Getenv("ANTIGRAVITY_PROJECT_ID"))
		}

		caps := s.backendCapabilities()
		if caps["mode"] == "conversation_service" {
			reqPayload := map[string]any{
				"prompt": []map[string]string{{"text": prompt}},
			}
			if projectID != "" {
				reqPayload["projectId"] = projectID
			}
			if strings.TrimSpace(body.Title) != "" {
				reqPayload["title"] = strings.TrimSpace(body.Title)
			}
			if strings.TrimSpace(body.Model) != "" {
				reqPayload["model"] = strings.TrimSpace(body.Model)
			}
			if len(body.Tags) > 0 {
				reqPayload["tags"] = body.Tags
			}
			status, data, err := s.callConversationService("CreateConversation", reqPayload)
			if err != nil {
				writeJSON(w, status, map[string]any{"ok": false, "via": "conversation_service", "error": err.Error()})
				return
			}
			if status == http.StatusOK {
				resp := map[string]any{"ok": true, "via": "conversation_service"}
				for k, v := range data {
					resp[k] = v
				}
				writeJSON(w, http.StatusOK, resp)
			} else {
				writeJSON(w, status, map[string]any{"ok": false, "via": "conversation_service", "detail": data})
			}
			return
		}

		if caps["has_agentapi"] == true {
			args := []string{"new-conversation"}
			if strings.TrimSpace(body.Model) != "" {
				args = append(args, "--model="+strings.TrimSpace(body.Model))
			}
			if strings.TrimSpace(body.Title) != "" {
				args = append(args, "--title="+strings.TrimSpace(body.Title))
			}
			args = append(args, prompt)
			ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, "agentapi", args...)
			out, err := cmd.CombinedOutput()
			if err != nil {
				writeJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "via": "agentapi", "error": err.Error(), "output": string(out)})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "via": "agentapi", "stdout": strings.TrimSpace(string(out))})
			return
		}

		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "Neither ConversationService nor agentapi is available"})

	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
	}
}

func (s *BridgeServer) handleConversationSubroutes(w http.ResponseWriter, r *http.Request) {
	if !s.checkAuth(w, r) {
		return
	}
	trimmed := strings.TrimPrefix(r.URL.Path, "/v1/conversations/")
	trimmed = strings.Trim(trimmed, "/")
	if trimmed == "" {
		writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": "Not found"})
		return
	}

	if r.Method == http.MethodGet && !strings.Contains(trimmed, "/") {
		status, data, err := s.callConversationService("GetConversation", map[string]any{"conversationId": trimmed})
		if err != nil {
			writeJSON(w, status, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, status, data)
		return
	}

	if r.Method == http.MethodPost && strings.HasSuffix(trimmed, "/messages") {
		convID := strings.TrimSuffix(trimmed, "/messages")
		convID = strings.Trim(convID, "/")
		if convID == "" || strings.Contains(convID, "/") {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "Invalid conversation ID"})
			return
		}
		var body struct {
			Prompt          string   `json:"prompt"`
			Model           string   `json:"model"`
			Title           string   `json:"title"`
			AsUser          *bool    `json:"asUser"`
			AttachmentPaths []string `json:"attachmentPaths"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 2*1024*1024)).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "Invalid JSON body"})
			return
		}
		validAttachments := s.validateAttachmentPaths(body.AttachmentPaths)
		prompt := strings.TrimSpace(body.Prompt)
		if prompt == "" && len(validAttachments) == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "Field 'prompt' is required"})
			return
		}
		if prompt == "" {
			prompt = "Please review the attached file(s)."
		}
		prompt = appendAttachmentsToPrompt(prompt, validAttachments)
		if _, err := exec.LookPath("agentapi"); err != nil {
			writeJSON(w, http.StatusNotImplemented, map[string]any{"ok": false, "error": "agentapi is required for follow-up messages"})
			return
		}
		asUser := true
		if body.AsUser != nil {
			asUser = *body.AsUser
		}
		args := []string{"send-message"}
		if asUser {
			args = append(args, "--as-user")
			if strings.TrimSpace(body.Model) != "" {
				args = append(args, "--model="+strings.TrimSpace(body.Model))
			}
		} else if strings.TrimSpace(body.Title) != "" {
			args = append(args, "--title="+strings.TrimSpace(body.Title))
		}
		args = append(args, convID, prompt)

		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "agentapi", args...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "via": "agentapi", "error": err.Error(), "output": string(out)})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":     true,
			"via":    "agentapi",
			"asUser": asUser,
			"stdout": strings.TrimSpace(string(out)),
		})
		return
	}

	writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": "Not found"})
}

func extractConversationSummaries(data map[string]any) []AgyConversationSummary {
	rawList, _ := data["conversations"].([]any)
	out := make([]AgyConversationSummary, 0, len(rawList))
	for _, item := range rawList {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		id, _ := m["id"].(string)
		if id == "" {
			continue
		}
		meta, _ := m["metadata"].(map[string]any)
		ann, _ := m["annotations"].(map[string]any)
		st, _ := m["state"].(map[string]any)

		title, _ := ann["title"].(string)
		if strings.TrimSpace(title) == "" {
			title, _ = st["summary"].(string)
		}
		if strings.TrimSpace(title) == "" {
			title = id
		}
		pid, _ := meta["projectId"].(string)
		runState, _ := st["runState"].(string)
		updateTime, _ := st["updateTime"].(string)
		out = append(out, AgyConversationSummary{
			ID:         id,
			Title:      title,
			ProjectID:  pid,
			RunState:   runState,
			UpdateTime: updateTime,
		})
	}
	return out
}

func (s *BridgeServer) startBonjour() {
	if runtime.GOOS != "darwin" {
		return
	}
	if _, err := exec.LookPath("dns-sd"); err != nil {
		return
	}
	s.mu.RLock()
	name := s.config.HostName
	connID := s.config.ConnectionID
	s.mu.RUnlock()
	cmd := exec.Command("dns-sd", "-R", name, "_yeet._tcp", "local", strconv.Itoa(s.port), "v=1", "id="+connID)
	if err := cmd.Start(); err == nil {
		s.bonjourCmd = cmd
		log.Printf("[yeet-bridge] Bonjour advertising _yeet._tcp as %q on port %d", name, s.port)
	}
}

func (s *BridgeServer) stopBonjour() {
	if s.bonjourCmd != nil && s.bonjourCmd.Process != nil {
		_ = s.bonjourCmd.Process.Kill()
		_, _ = s.bonjourCmd.Process.Wait()
	}
}

func openBrowserURL(target string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", target)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", target)
	default:
		cmd = exec.Command("xdg-open", target)
	}
	_ = cmd.Start()
}

func main() {
	host := strings.TrimSpace(os.Getenv("YEET_BRIDGE_HOST"))
	if host == "" {
		host = "0.0.0.0"
	}
	port := 27125
	if raw := strings.TrimSpace(os.Getenv("YEET_BRIDGE_PORT")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 65535 {
			port = n
		}
	}

	srv, err := NewBridgeServer(host, port, defaultDataDir(), defaultProjectsDir())
	if err != nil {
		log.Fatalf("[yeet-bridge] init failed: %v", err)
	}

	addr := net.JoinHostPort(host, strconv.Itoa(port))
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           srv.routes(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	cleanCtx, stopCleaner := context.WithCancel(context.Background())
	defer stopCleaner()
	srv.startInboxCleaner(cleanCtx, inboxRetention())

	srv.startBonjour()
	defer srv.stopBonjour()
	if srv.relayClient != nil {
		srv.relayClient.Start()
		defer srv.relayClient.Stop()
	}

	caps := srv.backendCapabilities()
	log.Printf("[yeet-bridge] Listening on http://%s (mode=%v, pair=http://127.0.0.1:%d/pair)", addr, caps["mode"], port)

	// Open pairing page once on first unpaired launch unless suppressed.
	if os.Getenv("AGY_NO_AUTO_OPEN") != "1" {
		srv.mu.RLock()
		unpaired := len(srv.config.PairedDevices) == 0
		srv.mu.RUnlock()
		if unpaired {
			go func() {
				time.Sleep(600 * time.Millisecond)
				openBrowserURL(fmt.Sprintf("http://127.0.0.1:%d/pair", port))
			}()
		}
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(ctx)
	}()

	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("[yeet-bridge] server error: %v", err)
	}
}
