package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestRelayClientRoundTrip(t *testing.T) {
	dir := t.TempDir()
	srv, err := NewBridgeServer("127.0.0.1", 27125, dir, dir)
	if err != nil {
		t.Fatalf("NewBridgeServer: %v", err)
	}

	expectedHash := relayTokenHash(srv.token)
	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}

	resultCh := make(chan relayResponseHeader, 1)
	bodyCh := make(chan []byte, 1)
	errCh := make(chan error, 1)

	mockRelay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/tunnel/") {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer "+expectedHash {
			http.Error(w, "bad token hash", http.StatusUnauthorized)
			return
		}
		if r.Header.Get("X-Relay-Secret") != "top-secret" {
			http.Error(w, "bad relay secret", http.StatusForbidden)
			return
		}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			errCh <- err
			return
		}
		defer conn.Close()

		// Send a relayed GET /v1/projects request over binary WS frame.
		reqFrame, err := encodeRelayFrame(relayRequestHeader{
			ID:     "req-1",
			Method: http.MethodGet,
			Path:   "/v1/projects",
			Headers: map[string]string{
				"Authorization": "Bearer " + srv.token,
			},
		}, nil)
		if err != nil {
			errCh <- err
			return
		}
		if err := conn.WriteMessage(websocket.BinaryMessage, reqFrame); err != nil {
			errCh <- err
			return
		}

		for {
			msgType, data, err := conn.ReadMessage()
			if err != nil {
				errCh <- err
				return
			}
			if msgType == websocket.TextMessage {
				continue
			}
			if len(data) < 4 {
				continue
			}
			hLen := int(data[0])<<24 | int(data[1])<<16 | int(data[2])<<8 | int(data[3])
			var respHdr relayResponseHeader
			if err := json.Unmarshal(data[4:4+hLen], &respHdr); err != nil {
				errCh <- err
				return
			}
			resultCh <- respHdr
			bodyCh <- data[4+hLen:]
			return
		}
	}))
	defer mockRelay.Close()

	srv.mu.Lock()
	srv.config.RelayURL = mockRelay.URL
	srv.config.RelaySecret = "top-secret"
	srv.mu.Unlock()

	srv.relayClient.Start()
	defer srv.relayClient.Stop()

	select {
	case err := <-errCh:
		t.Fatalf("mock relay error: %v", err)
	case respHdr := <-resultCh:
		body := <-bodyCh
		if respHdr.ID != "req-1" {
			t.Fatalf("expected req-1, got %q", respHdr.ID)
		}
		if respHdr.Status != http.StatusOK {
			t.Fatalf("expected 200, got %d (%s)", respHdr.Status, string(body))
		}
		var parsed map[string]any
		if err := json.Unmarshal(body, &parsed); err != nil || parsed["ok"] != true {
			t.Fatalf("unexpected body: %s", string(body))
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for relayed response (status=%+v)", srv.relayClient.Status())
	}
}
