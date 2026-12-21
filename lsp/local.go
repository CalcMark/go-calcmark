package lsp

import (
	"encoding/json"
	"fmt"

	"github.com/tliron/glsp"
)

// Local runs the server in the caller's process: requests go in as a
// method name and JSON params, results come back as JSON, and
// notifications (diagnostics, rendered documents) go to notify. It is for
// editor plugins that embed the engine, such as the Obsidian plugin,
// where there is no stdio or socket to speak LSP over.
type Local struct {
	handler glsp.Handler
	notify  glsp.NotifyFunc
}

// NewLocal returns a server whose notifications go to notify. notify may
// be called from another goroutine after a debounced evaluation.
func NewLocal(notify func(method string, params any)) *Local {
	s := NewServer()
	l := &Local{handler: s.wire, notify: notify}
	// The handshake a client would make; it cannot fail with these params.
	_, _ = l.Handle("initialize", json.RawMessage(`{"capabilities":{}}`))
	_, _ = l.Handle("initialized", json.RawMessage(`{}`))
	return l
}

// Handle runs one request or notification and returns its result as JSON
// ("null" for notifications and empty results).
func (l *Local) Handle(method string, params json.RawMessage) (json.RawMessage, error) {
	r, validMethod, validParams, err := l.handler.Handle(&glsp.Context{
		Method: method,
		Params: params,
		Notify: l.notify,
		Call:   func(string, any, any) {},
	})
	switch {
	case !validMethod:
		return nil, fmt.Errorf("unknown method %q", method)
	case !validParams:
		return nil, fmt.Errorf("invalid params for %s: %w", method, err)
	case err != nil:
		return nil, err
	}
	return json.Marshal(r)
}
