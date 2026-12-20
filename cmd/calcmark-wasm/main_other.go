//go:build !(js && wasm)

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "calcmark-wasm runs only as WebAssembly: GOOS=js GOARCH=wasm go build ./cmd/calcmark-wasm")
	os.Exit(2)
}
