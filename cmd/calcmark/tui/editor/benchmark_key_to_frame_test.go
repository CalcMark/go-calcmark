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

const benchFrontmatter = "---\ncalcmark:\n  exchange:\n    USD_EUR: 0.92\n  globals:\n    tax_rate: 0.32\n---\n"

// BenchmarkEditorOps times whole user actions on a 1,000-line document: the
// key press, any evaluation it starts, and the frame that follows.
func BenchmarkEditorOps(b *testing.B) {
	key := func(code rune, mod tea.KeyMod) tea.KeyPressMsg { return tea.KeyPressMsg{Code: code, Mod: mod} }
	send := func(m tea.Model, msgs ...tea.Msg) tea.Model {
		for _, msg := range msgs {
			m, _ = m.Update(msg)
		}
		return m
	}
	ops := []struct {
		name string
		run  func(m tea.Model, i int) tea.Model
	}{
		{"page", func(m tea.Model, i int) tea.Model {
			if i%40 < 20 {
				return send(m, key(tea.KeyPgDown, 0))
			}
			return send(m, key(tea.KeyPgUp, 0))
		}},
		{"wheel", func(m tea.Model, i int) tea.Model {
			if i%400 < 200 {
				return send(m, tea.MouseWheelMsg{Button: tea.MouseWheelDown})
			}
			return send(m, tea.MouseWheelMsg{Button: tea.MouseWheelUp})
		}},
		{"select", func(m tea.Model, i int) tea.Model {
			if i%400 < 200 {
				return send(m, key(tea.KeyDown, tea.ModShift))
			}
			return send(m, key(tea.KeyUp, tea.ModShift))
		}},
		{"evaluate", func(m tea.Model, i int) tea.Model {
			code := rune('0' + i%10)
			m = send(m, key(tea.KeyEnd, 0), key(tea.KeyBackspace, 0), tea.KeyPressMsg{Code: code, Text: string(code)})
			return send(m, evalDebounceMsg{editBufSnapshot: m.(Model).editBuf})
		}},
		{"enter", func(m tea.Model, i int) tea.Model {
			if i%2 == 0 {
				return send(m, key(tea.KeyEnd, 0), key(tea.KeyEnter, 0))
			}
			return send(m, key(tea.KeyBackspace, 0))
		}},
	}
	for _, op := range ops {
		for _, front := range []string{"", benchFrontmatter} {
			name := op.name
			if front != "" {
				name += "/frontmatter"
			}
			b.Run(name, func(b *testing.B) {
				doc, err := document.NewDocument(front + benchDoc(125))
				if err != nil {
					b.Fatal(err)
				}
				m := send(New(doc), tea.WindowSizeMsg{Width: 120, Height: 40})
				for range 4 {
					m = send(m, key(tea.KeyDown, 0))
				}
				b.ReportAllocs()
				i := 0
				for b.Loop() {
					m = op.run(m, i)
					_ = m.View()
					i++
				}
			})
		}
	}
	b.Run("open", func(b *testing.B) {
		src := benchDoc(125)
		b.ReportAllocs()
		for b.Loop() {
			doc, err := document.NewDocument(src)
			if err != nil {
				b.Fatal(err)
			}
			_ = send(New(doc), tea.WindowSizeMsg{Width: 120, Height: 40}).View()
		}
	})
}
