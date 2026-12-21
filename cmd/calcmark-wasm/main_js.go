//go:build js && wasm

package main

import (
	"encoding/json"
	"syscall/js"

	"github.com/CalcMark/go-calcmark/v2/lsp"
)

func main() {
	js.Global().Set("calcmarkFenceResults", js.FuncOf(func(_ js.Value, args []js.Value) any {
		source, options := "", ""
		if len(args) > 0 {
			source = args[0].String()
		}
		if len(args) > 1 && args[1].Type() == js.TypeString {
			options = args[1].String()
		}
		return fenceResultsJSON(source, options)
	}))
	server := lsp.NewLocal(func(method string, params any) {
		notify := js.Global().Get("calcmarkLSPNotify")
		if notify.Type() != js.TypeFunction {
			return
		}
		raw, err := json.Marshal(params)
		if err != nil {
			return
		}
		notify.Invoke(method, string(raw))
	})
	js.Global().Set("calcmarkLSP", js.FuncOf(func(_ js.Value, args []js.Value) any {
		method, params := "", ""
		if len(args) > 0 {
			method = args[0].String()
		}
		if len(args) > 1 && args[1].Type() == js.TypeString {
			params = args[1].String()
		}
		return lspJSON(server, method, params)
	}))
	// Signal readiness, then keep the Go runtime alive for later calls.
	if ready := js.Global().Get("calcmarkReady"); ready.Type() == js.TypeFunction {
		ready.Invoke()
	}
	select {}
}
