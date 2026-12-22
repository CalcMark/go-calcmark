//go:build !(js && wasm)

package lsp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestServeWebSocket_InitializeAndHover(t *testing.T) {
	srv := NewServer()
	upgrader := websocket.Upgrader{
		CheckOrigin: func(*http.Request) bool { return true },
	}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		srv.ServeWebSocket(conn)
	}))
	defer ts.Close()

	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("websocket dial failed: %v", err)
	}
	defer conn.Close()
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))

	send := func(msg map[string]any) {
		t.Helper()
		if err := conn.WriteJSON(msg); err != nil {
			t.Fatalf("write json failed: %v", err)
		}
	}

	readResponse := func(wantID float64) map[string]any {
		t.Helper()
		for {
			_, data, err := conn.ReadMessage()
			if err != nil {
				t.Fatalf("read message failed while waiting for id %.0f: %v", wantID, err)
			}
			var msg map[string]any
			if err := json.Unmarshal(data, &msg); err != nil {
				t.Fatalf("invalid json response: %v (%s)", err, string(data))
			}
			if id, ok := msg["id"].(float64); ok && id == wantID {
				return msg
			}
		}
	}

	// 1. Initialize
	send(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params":  map[string]any{"capabilities": map[string]any{}},
	})
	initResp := readResponse(1)
	result, ok := initResp["result"].(map[string]any)
	if !ok || result["capabilities"] == nil {
		t.Fatalf("expected capabilities in initialize result, got %+v", initResp)
	}

	// 2. Open document and hover over `price`
	uri := "file:///ws.cm"
	send(map[string]any{
		"jsonrpc": "2.0",
		"method":  "textDocument/didOpen",
		"params": map[string]any{
			"textDocument": map[string]any{
				"uri":        uri,
				"languageId": "calcmark",
				"version":    1,
				"text":       "price = $100\n",
			},
		},
	})
	send(map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "textDocument/hover",
		"params": map[string]any{
			"textDocument": map[string]any{"uri": uri},
			"position":     map[string]any{"line": 0, "character": 1},
		},
	})
	hoverResp := readResponse(2)
	hoverResult, ok := hoverResp["result"].(map[string]any)
	if !ok || hoverResult["contents"] == nil {
		t.Fatalf("expected hover result over websocket, got %+v", hoverResp)
	}

	// 3. Shutdown
	send(map[string]any{
		"jsonrpc": "2.0",
		"id":      3,
		"method":  "shutdown",
	})
	_ = readResponse(3)
}
