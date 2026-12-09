package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	relayTokenHashPrefix = "yeet-relay-v1:"
	relayMaxFrameBytes   = 24 * 1024 * 1024 // 24 MiB
	relayPingInterval    = 25 * time.Second
	relayReadTimeout     = 75 * time.Second
)

type RelayStatus struct {
	State       string `json:"state"` // "disabled" | "connecting" | "connected" | "error"
	RelayURL    string `json:"relayURL,omitempty"`
	EndpointURL string `json:"endpointURL,omitempty"`
	ConnectedAt string `json:"connectedAt,omitempty"`
	LastError   string `json:"lastError,omitempty"`
}

type relayRequestHeader struct {
	ID      string            `json:"id"`
	Method  string            `json:"method"`
	Path    string            `json:"path"`
	Headers map[string]string `json:"headers"`
}

type relayResponseHeader struct {
	ID      string            `json:"id"`
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers"`
}

type RelayClient struct {
	server *BridgeServer

	mu       sync.RWMutex
	status   RelayStatus
	reloadCh chan struct{}
	cancel   context.CancelFunc
	wg       sync.WaitGroup
}

func NewRelayClient(server *BridgeServer) *RelayClient {
	return &RelayClient{
		server:   server,
		status:   RelayStatus{State: "disabled"},
		reloadCh: make(chan struct{}, 1),
	}
}

func (r *RelayClient) Start() {
	ctx, cancel := context.WithCancel(context.Background())
	r.mu.Lock()
	r.cancel = cancel
	r.mu.Unlock()

	r.wg.Add(1)
	go func() {
		defer r.wg.Done()
		r.run(ctx)
	}()
}

func (r *RelayClient) Stop() {
	r.mu.Lock()
	cancel := r.cancel
	r.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	r.wg.Wait()
}

func (r *RelayClient) Reload() {
	select {
	case r.reloadCh <- struct{}{}:
	default:
	}
}

func (r *RelayClient) Status() RelayStatus {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.status
}

func (r *RelayClient) setStatus(st RelayStatus) {
	r.mu.Lock()
	r.status = st
	r.mu.Unlock()
}

func relayTokenHash(token string) string {
	sum := sha256.Sum256([]byte(relayTokenHashPrefix + token))
	return hex.EncodeToString(sum[:])
}

func buildRelayTunnelWSURL(baseURL, connectionID string) (string, error) {
	u, err := url.Parse(strings.TrimRight(strings.TrimSpace(baseURL), "/"))
	if err != nil || u.Host == "" {
		return "", errors.New("invalid relay URL")
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		u.Scheme = "wss"
	case "http":
		u.Scheme = "ws"
	case "wss", "ws":
		// keep
	default:
		return "", fmt.Errorf("unsupported relay URL scheme: %s", u.Scheme)
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/tunnel/" + url.PathEscape(connectionID)
	u.RawQuery = ""
	u.Fragment = ""
	return u.String(), nil
}

func buildRelayBridgeHTTPURL(baseURL, connectionID string) string {
	trimmed := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if trimmed == "" || connectionID == "" {
		return ""
	}
	return trimmed + "/bridge/" + url.PathEscape(connectionID)
}

func encodeRelayFrame(header any, body []byte) ([]byte, error) {
	headerBytes, err := json.Marshal(header)
	if err != nil {
		return nil, err
	}
	buf := make([]byte, 4+len(headerBytes)+len(body))
	binary.BigEndian.PutUint32(buf[0:4], uint32(len(headerBytes)))
	copy(buf[4:4+len(headerBytes)], headerBytes)
	copy(buf[4+len(headerBytes):], body)
	return buf, nil
}

func decodeRelayRequestFrame(raw []byte) (relayRequestHeader, []byte, error) {
	var hdr relayRequestHeader
	if len(raw) < 4 {
		return hdr, nil, errors.New("frame too short")
	}
	headerLen := int(binary.BigEndian.Uint32(raw[0:4]))
	if headerLen <= 0 || 4+headerLen > len(raw) {
		return hdr, nil, errors.New("invalid frame header length")
	}
	if err := json.Unmarshal(raw[4:4+headerLen], &hdr); err != nil {
		return hdr, nil, err
	}
	return hdr, raw[4+headerLen:], nil
}

func (r *RelayClient) currentConfig() (relayURL, relaySecret, connectionID string) {
	r.server.mu.RLock()
	defer r.server.mu.RUnlock()
	return strings.TrimRight(strings.TrimSpace(r.server.config.RelayURL), "/"),
		strings.TrimSpace(r.server.config.RelaySecret),
		r.server.config.ConnectionID
}

func (r *RelayClient) run(ctx context.Context) {
	backoff := 1 * time.Second
	for {
		if ctx.Err() != nil {
			return
		}
		relayURL, relaySecret, connID := r.currentConfig()
		if relayURL == "" {
			r.setStatus(RelayStatus{State: "disabled"})
			backoff = 1 * time.Second
			select {
			case <-ctx.Done():
				return
			case <-r.reloadCh:
				continue
			}
		}

		wsURL, err := buildRelayTunnelWSURL(relayURL, connID)
		if err != nil {
			r.setStatus(RelayStatus{
				State:     "error",
				RelayURL:  relayURL,
				LastError: err.Error(),
			})
			select {
			case <-ctx.Done():
				return
			case <-r.reloadCh:
				continue
			case <-time.After(10 * time.Second):
				continue
			}
		}

		endpointURL := buildRelayBridgeHTTPURL(relayURL, connID)
		r.setStatus(RelayStatus{
			State:       "connecting",
			RelayURL:    relayURL,
			EndpointURL: endpointURL,
		})

		sessionCtx, sessionCancel := context.WithCancel(ctx)
		go func() {
			select {
			case <-r.reloadCh:
				sessionCancel()
			case <-sessionCtx.Done():
			}
		}()

		connectedAt, connErr := r.connectAndServe(sessionCtx, wsURL, relayURL, endpointURL, relaySecret)
		sessionCancel()

		if ctx.Err() != nil {
			return
		}

		// If the session stayed connected for at least 15s, reset backoff.
		if !connectedAt.IsZero() && time.Since(connectedAt) > 15*time.Second {
			backoff = 1 * time.Second
		}

		// If config changed while disconnecting, reconnect immediately without sleeping.
		nextURL, nextSecret, _ := r.currentConfig()
		if nextURL != relayURL || nextSecret != relaySecret {
			backoff = 1 * time.Second
			continue
		}

		errMsg := "connection closed"
		if connErr != nil {
			errMsg = connErr.Error()
		}
		r.setStatus(RelayStatus{
			State:       "error",
			RelayURL:    relayURL,
			EndpointURL: endpointURL,
			LastError:   errMsg,
		})
		log.Printf("[yeet-bridge] Relay disconnected (%s); reconnecting in %s", errMsg, backoff)

		select {
		case <-ctx.Done():
			return
		case <-r.reloadCh:
			backoff = 1 * time.Second
		case <-time.After(backoff):
			backoff *= 2
			if backoff > 30*time.Second {
				backoff = 30 * time.Second
			}
		}
	}
}

func relayProxyFunc(req *http.Request) (*url.URL, error) {
	if u, err := http.ProxyFromEnvironment(req); err != nil || u != nil {
		return u, err
	}
	if req == nil || req.URL == nil {
		return nil, nil
	}
	host := req.URL.Hostname()
	if host == "localhost" || host == "127.0.0.1" || host == "::1" {
		return nil, nil
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return nil, nil
	}
	if runtime.GOOS == "darwin" {
		return detectDarwinSystemProxy()
	}
	return nil, nil
}

func detectDarwinSystemProxy() (*url.URL, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	out, err := exec.CommandContext(ctx, "scutil", "--proxy").Output()
	if err != nil {
		return nil, nil
	}
	kv := map[string]string{}
	for _, line := range strings.Split(string(out), "\n") {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		k := strings.TrimSpace(parts[0])
		v := strings.TrimSpace(parts[1])
		if k != "" && v != "" {
			kv[k] = v
		}
	}
	if kv["HTTPSEnable"] == "1" && kv["HTTPSProxy"] != "" && kv["HTTPSPort"] != "" {
		return url.Parse("http://" + net.JoinHostPort(kv["HTTPSProxy"], kv["HTTPSPort"]))
	}
	if kv["HTTPEnable"] == "1" && kv["HTTPProxy"] != "" && kv["HTTPPort"] != "" {
		return url.Parse("http://" + net.JoinHostPort(kv["HTTPProxy"], kv["HTTPPort"]))
	}
	if kv["SOCKSEnable"] == "1" && kv["SOCKSProxy"] != "" && kv["SOCKSPort"] != "" {
		return url.Parse("socks5://" + net.JoinHostPort(kv["SOCKSProxy"], kv["SOCKSPort"]))
	}
	return nil, nil
}

func (r *RelayClient) connectAndServe(ctx context.Context, wsURL, relayURL, endpointURL, relaySecret string) (time.Time, error) {
	dialer := websocket.Dialer{
		Proxy:            relayProxyFunc,
		HandshakeTimeout: 15 * time.Second,
	}
	headers := http.Header{}
	headers.Set("Authorization", "Bearer "+relayTokenHash(r.server.token))
	if relaySecret != "" {
		headers.Set("X-Relay-Secret", relaySecret)
	}

	conn, resp, err := dialer.DialContext(ctx, wsURL, headers)
	if err != nil {
		if resp != nil {
			return time.Time{}, fmt.Errorf("handshake HTTP %d: %w", resp.StatusCode, err)
		}
		return time.Time{}, err
	}
	defer conn.Close()

	connectedAt := time.Now().UTC()
	r.setStatus(RelayStatus{
		State:       "connected",
		RelayURL:    relayURL,
		EndpointURL: endpointURL,
		ConnectedAt: connectedAt.Format(time.RFC3339),
	})
	log.Printf("[yeet-bridge] Cloudflare Relay connected: %s", endpointURL)

	conn.SetReadLimit(relayMaxFrameBytes)
	_ = conn.SetReadDeadline(time.Now().Add(relayReadTimeout))

	var writeMu sync.Mutex
	writeMessage := func(msgType int, payload []byte) error {
		writeMu.Lock()
		defer writeMu.Unlock()
		_ = conn.SetWriteDeadline(time.Now().Add(30 * time.Second))
		return conn.WriteMessage(msgType, payload)
	}

	// Close the socket when context is cancelled (shutdown or config reload).
	doneCh := make(chan struct{})
	defer close(doneCh)
	go func() {
		select {
		case <-ctx.Done():
			_ = writeMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, "reloading"))
			_ = conn.Close()
		case <-doneCh:
		}
	}()

	// Periodic "ping" text frame answered by CF edge auto-response without waking DO.
	go func() {
		ticker := time.NewTicker(relayPingInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if err := writeMessage(websocket.TextMessage, []byte("ping")); err != nil {
					_ = conn.Close()
					return
				}
			case <-doneCh:
				return
			}
		}
	}()

	handler := r.server.routes()
	for {
		msgType, data, err := conn.ReadMessage()
		if err != nil {
			return connectedAt, err
		}
		_ = conn.SetReadDeadline(time.Now().Add(relayReadTimeout))

		if msgType == websocket.TextMessage {
			// "pong" heartbeat response from Cloudflare edge.
			continue
		}
		if msgType != websocket.BinaryMessage {
			continue
		}

		reqHdr, reqBody, err := decodeRelayRequestFrame(data)
		if err != nil || reqHdr.ID == "" {
			continue
		}

		go func(hdr relayRequestHeader, body []byte) {
			respFrame := r.executeLocalRequest(ctx, handler, hdr, body)
			if respFrame == nil {
				return
			}
			if err := writeMessage(websocket.BinaryMessage, respFrame); err != nil {
				log.Printf("[yeet-bridge] Relay write error for %s: %v", hdr.ID, err)
			}
		}(reqHdr, reqBody)
	}
}

func (r *RelayClient) executeLocalRequest(ctx context.Context, handler http.Handler, hdr relayRequestHeader, body []byte) []byte {
	targetPath := hdr.Path
	if !strings.HasPrefix(targetPath, "/") {
		targetPath = "/" + targetPath
	}

	req, err := http.NewRequestWithContext(ctx, hdr.Method, "http://relay.local"+targetPath, bytes.NewReader(body))
	if err != nil {
		return r.encodeErrorFrame(hdr.ID, http.StatusBadRequest, "invalid relayed request")
	}
	// Mark RemoteAddr as non-loopback so localhost-only routes (/pair*) stay protected.
	req.RemoteAddr = "192.0.2.1:443"
	for k, v := range hdr.Headers {
		req.Header.Set(k, v)
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	respHeaders := map[string]string{}
	for k, vals := range rec.Header() {
		if len(vals) > 0 {
			respHeaders[k] = vals[0]
		}
	}
	frame, err := encodeRelayFrame(relayResponseHeader{
		ID:      hdr.ID,
		Status:  rec.Code,
		Headers: respHeaders,
	}, rec.Body.Bytes())
	if err != nil {
		return nil
	}
	return frame
}

func (r *RelayClient) encodeErrorFrame(id string, status int, msg string) []byte {
	body, _ := json.Marshal(map[string]any{"ok": false, "error": msg})
	frame, _ := encodeRelayFrame(relayResponseHeader{
		ID:      id,
		Status:  status,
		Headers: map[string]string{"Content-Type": "application/json; charset=utf-8"},
	}, body)
	return frame
}
