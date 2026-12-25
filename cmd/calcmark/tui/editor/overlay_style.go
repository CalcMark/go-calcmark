package editor

import (
	"image/color"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"github.com/charmbracelet/x/ansi"

	"charm.land/lipgloss/v2"
	"github.com/CalcMark/go-calcmark/v2/cmd/calcmark/config/theme"
)

// OverlayStyle holds the shared rendering primitives for all modal overlays
// (help, export, command menu, file picker). Using a shared struct eliminates
// duplicated border/background definitions and ensures visual consistency.
type OverlayStyle struct {
	InnerWidth   int
	BorderStyle  lipgloss.Style
	ItemBg       color.Color
	SelectedBg   color.Color
	TopBorder    string
	BottomBorder string
	LeftBorder   string
	RightBorder  string
	SepLine      string
	HintStyle    lipgloss.Style
}

// NewOverlayStyle creates an OverlayStyle with the given inner width.
// All colors come from the palette so they adapt to light/dark mode.
func NewOverlayStyle(innerWidth int) OverlayStyle {
	bs := lipgloss.NewStyle().
		Foreground(theme.OverlayBorder).
		Background(theme.OverlayBg)

	return OverlayStyle{
		InnerWidth:   innerWidth,
		BorderStyle:  bs,
		ItemBg:       theme.OverlayBg,
		SelectedBg:   theme.PopupSelectedBg,
		TopBorder:    bs.Render("╭" + strings.Repeat("─", innerWidth) + "╮"),
		BottomBorder: bs.Render("╰" + strings.Repeat("─", innerWidth) + "╯"),
		LeftBorder:   bs.Render("│"),
		RightBorder:  bs.Render("│"),
		SepLine:      bs.Render(strings.Repeat("─", innerWidth)),
		HintStyle: lipgloss.NewStyle().
			Foreground(theme.Hint).
			Background(theme.OverlayBg).
			Italic(true),
	}
}

// visibleRows returns the rows that fit in height, starting at offset, moved
// as little as needed to keep the focus row in view. Pass focus -1 to scroll
// freely. The offset actually used is returned for the next frame.
func visibleRows(rows []string, offset, focus, height int) ([]string, int) {
	height = max(height, 1)
	if focus >= 0 {
		offset = max(min(offset, focus), focus-height+1)
	}
	offset = max(min(offset, len(rows)-height), 0)
	return rows[offset:min(offset+height, len(rows))], offset
}

// PadLine creates a line padded to InnerWidth with the given foreground/background.
func (o OverlayStyle) PadLine(content string, fg color.Color, bg color.Color, bold bool) string {
	style := lipgloss.NewStyle().Foreground(fg).Background(bg)
	if bold {
		style = style.Bold(true)
	}
	visualWidth := lipgloss.Width(content)
	if visualWidth < o.InnerWidth {
		content += strings.Repeat(" ", o.InnerWidth-visualWidth)
	}
	return style.Render(content)
}

// WrapRow wraps content with left and right border characters.
func (o OverlayStyle) WrapRow(content string) string {
	return o.LeftBorder + content + o.RightBorder
}

// HintRow renders a hint line wrapped in borders.
func (o OverlayStyle) HintRow(hint string) string {
	visualWidth := lipgloss.Width(hint)
	if visualWidth < o.InnerWidth {
		hint += strings.Repeat(" ", o.InnerWidth-visualWidth)
	}
	return o.WrapRow(o.HintStyle.Render(hint))
}

// SepRow renders a separator line wrapped in borders.
func (o OverlayStyle) SepRow() string {
	return o.WrapRow(o.SepLine)
}

// PadStyled fills an already styled line up to the inner width.
func (o OverlayStyle) PadStyled(line string, bg color.Color) string {
	line = ansi.Truncate(line, o.InnerWidth, "…")
	pad := lipgloss.NewStyle().Background(bg)
	return line + pad.Render(strings.Repeat(" ", o.InnerWidth-lipgloss.Width(line)))
}

// keyHints lists keys and what they do on one line, after a margin.
func (o OverlayStyle) keyHints(keys []key.Binding) string {
	muted := lipgloss.NewStyle().Foreground(theme.Hint).Background(o.ItemBg)
	h := help.New()
	h.SetWidth(o.InnerWidth - 1)
	h.Styles.ShortKey = muted.Foreground(theme.Text)
	h.Styles.ShortDesc = muted
	h.Styles.ShortSeparator = muted
	h.Styles.Ellipsis = muted
	return maintainBackground(" "+h.ShortHelpView(keys), o.ItemBg)
}
