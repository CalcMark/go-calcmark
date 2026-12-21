//go:build js && wasm

package lsp

import (
	"fmt"
	"os"
)

type stderrLogger struct{}

func newLogger() logger { return stderrLogger{} }

func (stderrLogger) Infof(format string, args ...any) {}

func (stderrLogger) Errorf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "[calcmark-lsp] "+format+"\n", args...)
}

// debugLog is silent in an editor plugin: its console is the user's.
func debugLog(string, ...any) {}
