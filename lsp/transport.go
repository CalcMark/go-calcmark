//go:build !(js && wasm)

package lsp

import (
	"fmt"
	"os"

	"github.com/gorilla/websocket"
	"github.com/tliron/commonlog"
	glspServer "github.com/tliron/glsp/server"
)

func newLogger() logger { return commonlog.GetLogger(serverName) }

// debugLog traces requests to stderr, which an LSP client shows as the
// server's log.
func debugLog(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "[calcmark-lsp] "+format+"\n", args...)
}

// The stdio and WebSocket transports live here so the WebAssembly build,
// which runs the server in process (local.go), leaves out the networking
// and SSH code they pull in.

// RunStdio starts the LSP server over stdio.
func (s *Server) RunStdio() error {
	return glspServer.NewServer(s.wire, serverName, false).RunStdio()
}

// ServeWebSocket serves the LSP protocol over an existing WebSocket connection.
// This blocks until the connection is closed. Intended for embedding the LSP
// inside an HTTP server that handles the WebSocket upgrade externally.
func (s *Server) ServeWebSocket(conn *websocket.Conn) {
	glspServer.NewServer(s.wire, serverName, false).ServeWebSocket(conn)
}
