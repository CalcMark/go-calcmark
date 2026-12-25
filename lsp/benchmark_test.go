package lsp

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

// mixedDocument has a heading, a sentence and a small calculation per section,
// eight lines in all.
func mixedDocument(sections int) string {
	var b strings.Builder
	for i := range sections {
		fmt.Fprintf(&b, "## Section %d\n\nSome **bold** prose about section %d.\n\nprice_%d = $%d\ntax_%d = price_%d * 8%%\ntotal_%d = price_%d + tax_%d\n\n", i, i, i, 100+i, i, i, i, i, i)
	}
	return b.String()
}

// BenchmarkDocumentRefresh times what the server does after each pause in typing.
func BenchmarkDocumentRefresh(b *testing.B) {
	for _, n := range []int{125, 1000} {
		src := mixedDocument(n)
		s := NewServer()
		b.Run(fmt.Sprintf("evaluate/%dlines", n*8), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				s.evaluateAs(context.Background(), src, 5, "")
			}
		})
		snap := s.evaluateAs(context.Background(), src, 5, "")
		b.Run(fmt.Sprintf("html/%dlines", n*8), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				s.renderHTML(snap)
			}
		})
	}
}
