package lsp

// logger is the little logging the server does. The stdio/WebSocket build
// logs through commonlog (transport.go); the WebAssembly build, which runs
// inside an editor plugin, logs to the browser console (logger_wasm.go).
type logger interface {
	Infof(format string, args ...any)
	Errorf(format string, args ...any)
}
