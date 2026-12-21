package lsp

import (
	"fmt"
	"strings"

	specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

// buildFrontmatterHover returns an *lspHover for registered CalcMark
// frontmatter keys when the cursor sits on a key or its value. Returns nil
// when the cursor is outside the frontmatter region, on a fence, on a blank
// line, or on an unregistered (Extra) key — the caller should fall through to
// regular hover dispatch in those cases.
//
// Content is Markdown formatted as:
//
//	**<name>** *(<type-label>)*
//
//	<docstring>
//
// For EnumString keys the type label includes the accepted values, e.g.
// `enum: si | imperial`.
//
// Complexity: O(|frontmatter source|) for region detection, O(|Registry|) for
// lookup — per D10.
func buildFrontmatterHover(source string, position protocol.Position) *lspHover {
	region, ok := DetectRegion(source)
	if !ok {
		return nil
	}
	ctx := ClassifyCursor(region, position)
	if !ctx.InRegion {
		return nil
	}
	switch ctx.Position {
	case CursorFence, CursorOutside:
		return nil
	}
	if ctx.Key == specDoc.NamespaceKey && !ctx.Namespaced {
		return &lspHover{
			Contents: protocol.MarkupContent{Kind: protocol.MarkupKindMarkdown, Value: namespaceHoverText},
		}
	}
	if fc, ok := fieldAt(region, position); ok {
		if field, ok := fc.key.LookupField(fc.name); ok {
			return &lspHover{
				Contents: protocol.MarkupContent{
					Kind:  protocol.MarkupKindMarkdown,
					Value: renderFrontmatterFieldHover(fc.key, field),
				},
			}
		}
	}
	key, ok := calcMarkKeyAt(ctx)
	if !ok {
		return nil
	}
	return &lspHover{
		Contents: protocol.MarkupContent{
			Kind:  protocol.MarkupKindMarkdown,
			Value: renderFrontmatterKeyHover(key),
		},
	}
}

// namespaceHoverText describes the `calcmark:` frontmatter key.
const namespaceHoverText = "**calcmark** *(settings)*\n\nHolds every CalcMark setting (mode, globals, exchange, scale, convert_to, …). Other keys in the frontmatter belong to other tools, such as Hugo or Obsidian."

// renderFrontmatterKeyHover formats the Markdown body for a registered key.
func renderFrontmatterKeyHover(key specDoc.RegisteredKey) string {
	return fmt.Sprintf("**%s** *(%s)*\n\n%s", key.Name, frontmatterTypeLabel(key), key.Doc)
}

// frontmatterTypeLabel renders a human-readable type label for hover display.
// EnumString keys inline the accepted values for at-a-glance learning.
func frontmatterTypeLabel(key specDoc.RegisteredKey) string {
	switch key.Type {
	case specDoc.FrontmatterKeyEnumString:
		if len(key.EnumValues) > 0 {
			return "enum: " + strings.Join(key.EnumValues, " | ")
		}
		return "enum"
	case specDoc.FrontmatterKeyMapStringDecimal:
		return "map<string, decimal>"
	case specDoc.FrontmatterKeyMapStringString:
		return "map<string, expression>"
	case specDoc.FrontmatterKeyStruct:
		return "struct"
	default:
		return key.Type.String()
	}
}

// renderFrontmatterFieldHover formats the Markdown body for one sub-key of a
// setting: what it is, then each accepted value and what it means.
func renderFrontmatterFieldHover(key specDoc.RegisteredKey, field specDoc.RegisteredField) string {
	var b strings.Builder
	fmt.Fprintf(&b, "**%s.%s**\n\n%s", key.Name, field.Name, field.Doc)
	for i, opt := range field.Options {
		if i == 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "\n- `%s`: %s", opt.Value, opt.Doc)
	}
	return b.String()
}
