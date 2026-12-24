package geometry

import (
	"testing"
)

func TestWrapText(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		maxWidth int
		want     []string
	}{
		{
			name:     "empty string",
			text:     "",
			maxWidth: 20,
			want:     []string{""},
		},
		{
			name:     "fits in width",
			text:     "hello world",
			maxWidth: 20,
			want:     []string{"hello world"},
		},
		{
			name:     "exactly maxWidth",
			text:     "1234567890",
			maxWidth: 10,
			want:     []string{"1234567890"},
		},
		{
			name:     "wraps at space",
			text:     "hello world foo bar",
			maxWidth: 12,
			want:     []string{"hello world ", "foo bar"},
		},
		{
			name:     "hard wrap when no space",
			text:     "abcdefghijklmnop",
			maxWidth: 10,
			want:     []string{"abcdefghij", "klmnop"},
		},
		{
			name:     "multiple wraps",
			text:     "this is a really long line that should wrap multiple times",
			maxWidth: 15,
			want:     []string{"this is a ", "really long ", "line that ", "should wrap ", "multiple times"},
		},
		{
			name:     "zero width returns original",
			text:     "hello",
			maxWidth: 0,
			want:     []string{"hello"},
		},
		{
			name:     "negative width returns original",
			text:     "hello",
			maxWidth: -5,
			want:     []string{"hello"},
		},
		{
			name:     "long word without spaces uses character wrap",
			text:     "this is a reallylllllllllllllllllllll ong line",
			maxWidth: 20,
			want:     []string{"this is a ", "reallyllllllllllllll", "lllllll ong line"},
		},
		{
			name:     "partial word at end - no premature wrap",
			text:     "line that should wrap and so",
			maxWidth: 25,
			want:     []string{"line that should wrap ", "and so"},
		},
		{
			name:     "CJK double-width characters",
			text:     "你好世界test",
			maxWidth: 10,
			// 你好世界 = 8 visual width (4 chars x 2), test = 4 visual width
			// Total = 12, must wrap. 你好世界te = 10 (8+2), st = 2
			want: []string{"你好世界te", "st"},
		},
		{
			name:     "emoji double-width",
			text:     "hello 🎉 world",
			maxWidth: 10,
			// hello = 5, space = 1, 🎉 = 2, so "hello 🎉 " fits in 10
			want: []string{"hello 🎉 ", "world"},
		},
		{
			name:     "mixed unicode and ASCII",
			text:     "cafe\u0301 \u2615 time",
			maxWidth: 8,
			// cafe\u0301 = 4 (accented chars are single-width), space = 1, \u2615 = 2
			// "cafe\u0301 \u2615 " = 8 fits
			want: []string{"cafe\u0301 \u2615 ", "time"},
		},
		{
			name:     "single char wider than maxWidth",
			text:     "你",
			maxWidth: 1,
			// CJK char is 2 wide, maxWidth is 1 -- include it anyway
			want: []string{"你"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := WrapText(tt.text, tt.maxWidth)
			if len(got) != len(tt.want) {
				t.Errorf("WrapText() returned %d lines, want %d", len(got), len(tt.want))
				t.Logf("got:  %v", got)
				t.Logf("want: %v", tt.want)
				return
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("WrapText()[%d] = %q, want %q", i, got[i], tt.want[i])
				}
			}
		})
	}
}
