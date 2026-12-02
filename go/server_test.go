package mobileapp

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestMobileServerRPCAndEvents(t *testing.T) {
	tmp := t.TempDir()
	srv, err := StartServer(tmp, "127.0.0.1:0")
	if err != nil {
		t.Fatalf("StartServer: %v", err)
	}
	defer srv.Stop()

	// 1. /health
	resp, err := http.Get(srv.BaseURL + "/health")
	if err != nil {
		t.Fatalf("GET /health: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health status = %d", resp.StatusCode)
	}

	// 2. /rpc/EncodeQR
	body := bytes.NewBufferString(`{"args":["John 3:16"]}`)
	rpcResp, err := http.Post(srv.BaseURL+"/rpc/EncodeQR", "application/json", body)
	if err != nil {
		t.Fatalf("POST /rpc/EncodeQR: %v", err)
	}
	defer rpcResp.Body.Close()
	var out struct {
		Result string `json:"result"`
		Error  string `json:"error"`
	}
	if err := json.NewDecoder(rpcResp.Body).Decode(&out); err != nil {
		t.Fatalf("decode rpc: %v", err)
	}
	if out.Error != "" || !strings.HasPrefix(out.Result, "data:image/png;base64,") {
		t.Fatalf("unexpected EncodeQR result: %+v", out)
	}

	// 3. /events WebSocket
	wsURL := "ws" + strings.TrimPrefix(srv.BaseURL, "http") + "/events"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("ws dial: %v", err)
	}
	defer conn.Close()

	srv.App.emit("test:ping", "hello")
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, msg, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("ws read: %v", err)
	}
	if !strings.Contains(string(msg), "test:ping") {
		t.Fatalf("unexpected ws message: %s", string(msg))
	}
}
