//go:build js && wasm

package main

import "syscall/js"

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
	// Signal readiness, then keep the Go runtime alive for later calls.
	if ready := js.Global().Get("calcmarkReady"); ready.Type() == js.TypeFunction {
		ready.Invoke()
	}
	select {}
}
