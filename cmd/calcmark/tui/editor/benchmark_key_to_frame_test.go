package editor

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
)

func benchDoc(sections int) string {
	var b strings.Builder
	for i := range sections {
		fmt.Fprintf(&b, "## Section %d\n\nSome **bold** prose about section %d.\n\nprice_%d = $%d\ntax_%d = price_%d * 8%%\ntotal_%d = price_%d + tax_%d\n\n", i, i, i, 100+i, i, i, i, i, i)
	}
	return b.String()
}

func BenchmarkKeyToFrame(b *testing.B) {
	for _, mode := range []PreviewMode{PreviewFull, PreviewRendered} {
		for _, n := range []int{12, 125} {
			for _, k := range []struct {
				name string
				msg  tea.KeyPressMsg
			}{{"arrow", tea.KeyPressMsg{Code: tea.KeyDown}}, {"type", tea.KeyPressMsg{Code: 'x', Text: "x"}}} {
				b.Run(fmt.Sprintf("mode%d/%dlines/%s", mode, n*8, k.name), func(b *testing.B) {
					doc, _ := document.NewDocument(benchDoc(n))
					var m tea.Model = New(doc)
					em := m.(Model)
					em.previewMode = mode
					m, _ = em.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
					up := false
					b.ResetTimer()
					for range b.N {
						msg := k.msg
						if k.name == "arrow" && up {
							msg = tea.KeyPressMsg{Code: tea.KeyUp}
						}
						up = !up
						m, _ = m.Update(msg)
						_ = m.View()
					}
				})
			}
		}
	}
}
