package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPairingPayloadAndAuth(t *testing.T) {
	tmp := t.TempDir()
	projDir := filepath.Join(tmp, "projects")
	if err := os.MkdirAll(projDir, 0o755); err != nil {
		t.Fatal(err)
	}
	sampleProj := `{"id":"proj-1","name":"Obsidian沉淀","projectResources":{"resources":[{"folderUri":"file:///Users/test/Vault"}]}}`
	if err := os.WriteFile(filepath.Join(projDir, "proj-1.json"), []byte(sampleProj), 0o644); err != nil {
		t.Fatal(err)
	}

	srv, err := NewBridgeServer("127.0.0.1", 27125, filepath.Join(tmp, "data"), projDir)
	if err != nil {
		t.Fatal(err)
	}
	handler := srv.routes()

	// 1. /pair rejects non-loopback
	req := httptest.NewRequest(http.MethodGet, "/pair", nil)
	req.RemoteAddr = "192.168.1.50:55555"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for remote /pair, got %d", rec.Code)
	}

	// 2. /pair renders HTML + QR for loopback
	req = httptest.NewRequest(http.MethodGet, "/pair", nil)
	req.RemoteAddr = "127.0.0.1:55555"
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "data:image/png;base64,") {
		t.Fatalf("expected 200 with QR data URI, got %d", rec.Code)
	}

	// 3. Pairing payload round-trip
	payload, uri, _ := srv.pairingPayload()
	if !strings.HasPrefix(uri, "yeet://v1?data=") {
		t.Fatalf("unexpected uri: %s", uri)
	}
	rawJSON, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(uri, "yeet://v1?data="))
	if err != nil {
		t.Fatal(err)
	}
	var decoded PairingPayload
	if err := json.Unmarshal(rawJSON, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Token != payload.Token || decoded.Provider != "antigravity" || decoded.ConnectionID == "" {
		t.Fatalf("decoded payload mismatch: %+v", decoded)
	}

	// 4. Unauthorized /v1/projects fails with 401
	req = httptest.NewRequest(http.MethodGet, "/v1/projects", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}

	// 5. Authorized /v1/projects returns readable project name
	req = httptest.NewRequest(http.MethodGet, "/v1/projects", nil)
	req.Header.Set("Authorization", "Bearer "+srv.token)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Obsidian沉淀") {
		t.Fatalf("expected project name in body, got %d: %s", rec.Code, rec.Body.String())
	}

	// 6. Confirm pairing records device name
	req = httptest.NewRequest(http.MethodPost, "/v1/pair/confirm", bytes.NewBufferString(`{"deviceName":"Xheldon iPhone"}`))
	req.Header.Set("Authorization", "Bearer "+srv.token)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on pair confirm, got %d", rec.Code)
	}
	if len(srv.config.PairedDevices) != 1 || srv.config.PairedDevices[0].DeviceName != "Xheldon iPhone" {
		t.Fatalf("expected paired device recorded, got %+v", srv.config.PairedDevices)
	}

	// 7. Attachment upload via JSON base64 + path validation
	uploadBody := `{"filename":"../../evil/截屏.png","mimeType":"image/png","dataBase64":"iVBORw0KGgo="}`
	req = httptest.NewRequest(http.MethodPost, "/v1/attachments", bytes.NewBufferString(uploadBody))
	req.Header.Set("Authorization", "Bearer "+srv.token)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on attachment upload, got %d: %s", rec.Code, rec.Body.String())
	}
	var upResp struct {
		OK       bool   `json:"ok"`
		Path     string `json:"path"`
		Filename string `json:"filename"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &upResp); err != nil || !upResp.OK || upResp.Path == "" {
		t.Fatalf("unexpected upload response: %s", rec.Body.String())
	}
	if strings.Contains(upResp.Filename, "..") || strings.Contains(upResp.Filename, "/") {
		t.Fatalf("filename was not sanitized: %s", upResp.Filename)
	}
	validated := srv.validateAttachmentPaths([]string{upResp.Path, "/etc/passwd"})
	if len(validated) != 1 || validated[0] != upResp.Path {
		t.Fatalf("expected only inbox path validated, got %+v", validated)
	}
}

func TestInboxRetentionCleanup(t *testing.T) {
	tmp := t.TempDir()
	srv, err := NewBridgeServer("127.0.0.1", 27125, filepath.Join(tmp, "data"), filepath.Join(tmp, "projects"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(srv.inboxDir(), 0o700); err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	expiredPath := filepath.Join(srv.inboxDir(), "20261128-120000-aaaa-old.jpg")
	recentPath := filepath.Join(srv.inboxDir(), "20261202-120000-bbbb-within14d.jpg")
	freshPath := filepath.Join(srv.inboxDir(), "20261214-120000-cccc-today.jpg")
	subDir := filepath.Join(srv.inboxDir(), "keep-subdir")

	for _, p := range []string{expiredPath, recentPath, freshPath} {
		if err := os.WriteFile(p, []byte("img"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(subDir, 0o700); err != nil {
		t.Fatal(err)
	}

	oldTime := now.Add(-15 * 24 * time.Hour)
	withinTime := now.Add(-13 * 24 * time.Hour)
	if err := os.Chtimes(expiredPath, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(recentPath, withinTime, withinTime); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(subDir, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}

	removed := srv.cleanExpiredInbox(now, defaultInboxRetention)
	if removed != 1 {
		t.Fatalf("expected 1 expired file removed, got %d", removed)
	}
	if _, err := os.Stat(expiredPath); !os.IsNotExist(err) {
		t.Fatalf("expected expired file to be deleted, stat err=%v", err)
	}
	for _, keep := range []string{recentPath, freshPath, subDir} {
		if _, err := os.Stat(keep); err != nil {
			t.Fatalf("expected %s to be preserved, got err=%v", keep, err)
		}
	}

	// Calling maybeCleanInboxIfDue again within 24h should skip rescanning even if another old file appears.
	anotherOld := filepath.Join(srv.inboxDir(), "20261120-120000-dddd-old2.jpg")
	if err := os.WriteFile(anotherOld, []byte("img"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(anotherOld, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	srv.maybeCleanInboxIfDue(now.Add(2*time.Hour), defaultInboxRetention)
	if _, err := os.Stat(anotherOld); err != nil {
		t.Fatalf("expected cleanup throttle within 24h to skip scan, got err=%v", err)
	}

	// After 24h wall-clock elapsed, maybeCleanInboxIfDue runs and deletes it.
	srv.maybeCleanInboxIfDue(now.Add(25*time.Hour), defaultInboxRetention)
	if _, err := os.Stat(anotherOld); !os.IsNotExist(err) {
		t.Fatalf("expected expired file deleted after 24h interval, stat err=%v", err)
	}
}
