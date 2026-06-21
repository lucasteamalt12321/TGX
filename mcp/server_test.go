package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lucasteamalt12321/TGX/internal/telegram"
)

func TestMCPHealth(t *testing.T) {
	dir := t.TempDir()
	client := telegram.NewMockClient(dir)
	client.Connect(context.Background())
	client.Login(context.Background(), "+123")

	server := NewServer(client)

	req := httptest.NewRequest("GET", "/api/health", nil)
	w := httptest.NewRecorder()

	server.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp["status"] != "ok" {
		t.Errorf("expected status ok, got %v", resp["status"])
	}
}

func TestMCPChats(t *testing.T) {
	dir := t.TempDir()
	client := telegram.NewMockClient(dir)
	client.Connect(context.Background())
	client.Login(context.Background(), "+123")

	server := NewServer(client)

	req := httptest.NewRequest("GET", "/api/chats", nil)
	w := httptest.NewRecorder()

	server.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp []map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if len(resp) == 0 {
		t.Error("expected chats")
	}
}

func TestMCPSend(t *testing.T) {
	dir := t.TempDir()
	client := telegram.NewMockClient(dir)
	client.Connect(context.Background())
	client.Login(context.Background(), "+123")

	server := NewServer(client)

	body := `{"chat_id":1001,"text":"hello"}`
	req := httptest.NewRequest("POST", "/api/send",
		bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}
