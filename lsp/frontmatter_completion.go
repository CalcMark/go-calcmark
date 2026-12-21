package lsp

import (
	"fmt"
	"sort"
	"strings"

	specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

// buildFrontmatterCompletions returns completion items for CalcMark
// frontmatter context. It returns:
//
//   - nil when the cursor is outside the frontmatter region, on a fence, or
//     at a value position with no fixed set of values
//   - inside a setting that takes a map (`measurement:`), its sub-keys that
//     aren't set yet, or the accepted values of the sub-key being filled in
//   - the registered keys that aren't set yet (sorted by name) when the cursor
//     is at a key position under `calcmark:`, including blank lines
//   - the enum values of the key (sorted) when the cursor is at a value
//     position for an EnumString-typed registered key
//
// Filtering decision: prefix filtering is intentionally NOT performed
// server-side. LSP clients filter the returned list client-side as the user
// types, which matches how the existing calc-block completion surfaces all
// functions/units.
//
// Complexity per D10: O(|Registry|) ≈ 6 iterations for the key branch;
// O(|EnumValues|) for the value branch.
func buildFrontmatterCompletions(source string, position protocol.Position) []protocol.CompletionItem {
	region, ok := DetectRegion(source)
	if !ok {
		return nil
	}
	ctx := ClassifyCursor(region, position)
	if !ctx.InRegion {
		return nil
	}

	if fc, ok := fieldAt(region, position); ok {
		return fieldCompletions(fc)
	}

	lineText := region.lines[int(position.Line)]
	col := int(position.Character)
	switch ctx.Position {
	case CursorFence, CursorOutside:
		return nil
	case CursorKey:
		if !ctx.Namespaced || startsAtMargin(lineText) {
			// New settings go under `calcmark:`; legacy top-level keys still
			// work but aren't offered.
			if start := region.namespaceStart; start > 0 && start != int(position.Line) {
				return nil
			}
			return []protocol.CompletionItem{namespaceCompletion()}
		}
		return registeredKeyCompletions(lineText, region.settingsBeside(int(position.Line)))
	case CursorValue:
		key, found := calcMarkKeyAt(ctx)
		if !found {
			return nil
		}
		if key.Type != specDoc.FrontmatterKeyEnumString {
			return nil
		}
		return enumValueCompletions(key, valueSeparator(lineText, col))
	}
	return nil
}

// namespaceCompletion is the one key offered at the top level: the
// `calcmark:` namespace that holds every CalcMark setting.
func namespaceCompletion() protocol.CompletionItem {
	kind := protocol.CompletionItemKindModule
	detail := "CalcMark settings"
	insert := specDoc.NamespaceKey + ":\n  "
	return protocol.CompletionItem{
		Label:      specDoc.NamespaceKey,
		Kind:       &kind,
		Detail:     &detail,
		InsertText: &insert,
		Documentation: protocol.MarkupContent{
			Kind:  protocol.MarkupKindMarkdown,
			Value: namespaceHoverText,
		},
	}
}

// startsAtMargin reports whether text starts at column 0, where a name is a
// top-level key even below the `calcmark:` block.
func startsAtMargin(lineText string) bool {
	return strings.TrimSpace(lineText) != "" && leadingSpace(lineText) == 0
}

// calcMarkKeyAt returns the registered key the cursor context names, if that
// key is CalcMark's where it sits: anywhere under `calcmark:`, and at the top
// level only for legacy keys (so a top-level `mode:` stays another tool's).
func calcMarkKeyAt(ctx CursorContext) (specDoc.RegisteredKey, bool) {
	if ctx.Key == "" {
		return specDoc.RegisteredKey{}, false
	}
	if !ctx.Namespaced && !specDoc.IsLegacyKey(ctx.Key) {
		return specDoc.RegisteredKey{}, false
	}
	return specDoc.LookupKey(ctx.Key)
}

// registeredKeyCompletions returns one CompletionItem per entry in the
// frontmatter Registry that isn't in taken, sorted by label. A key typed on a
// line without a colon brings its own.
func registeredKeyCompletions(lineText string, taken map[string]bool) []protocol.CompletionItem {
	items := make([]protocol.CompletionItem, 0, len(specDoc.Registry))
	kind := protocol.CompletionItemKindProperty
	for _, key := range specDoc.Registry {
		if taken[key.Name] {
			continue
		}
		detail := frontmatterTypeLabel(key)
		label := key.Name
		insertText := key.Name
		if !strings.Contains(lineText, ":") {
			insertText += ":"
			if !takesMap(key) {
				insertText += " "
			}
		}
		items = append(items, protocol.CompletionItem{
			Label:      label,
			Kind:       &kind,
			Detail:     &detail,
			InsertText: &insertText,
			Documentation: protocol.MarkupContent{
				Kind:  protocol.MarkupKindMarkdown,
				Value: renderFrontmatterKeyHover(key),
			},
		})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].Label < items[j].Label
	})
	return items
}

// enumValueCompletions returns one CompletionItem per enum value on an
// EnumString-typed registered key, sorted by label. separator goes before
// the inserted value (see valueSeparator).
func enumValueCompletions(key specDoc.RegisteredKey, separator string) []protocol.CompletionItem {
	if len(key.EnumValues) == 0 {
		return nil
	}
	items := make([]protocol.CompletionItem, 0, len(key.EnumValues))
	kind := protocol.CompletionItemKindEnumMember
	for _, v := range key.EnumValues {
		value := v
		detail := "value of " + key.Name
		insert := separator + v
		items = append(items, protocol.CompletionItem{
			Label:      value,
			Kind:       &kind,
			Detail:     &detail,
			InsertText: &insert,
			Documentation: protocol.MarkupContent{
				Kind:  protocol.MarkupKindMarkdown,
				Value: key.Doc,
			},
		})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].Label < items[j].Label
	})
	return items
}

// takesMap reports whether key is written as a block of `name: value` lines
// rather than on one line. `scale` and `convert_to` accept both; the short
// form is the common one.
func takesMap(key specDoc.RegisteredKey) bool {
	switch key.Type {
	case specDoc.FrontmatterKeyMapStringDecimal, specDoc.FrontmatterKeyMapStringString:
		return true
	}
	return key.Name == "measurement"
}

// valueSeparator returns the space YAML needs between `key:` and its value
// when the cursor sits right after the colon.
func valueSeparator(lineText string, col int) string {
	if col > 0 && col <= len(lineText) && lineText[col-1] == ':' {
		return " "
	}
	return ""
}

// fieldCompletions offers the sub-keys of fc.key that aren't set yet, or the
// accepted values of the sub-key under the cursor, in registry order
// (preferred first).
func fieldCompletions(fc fieldContext) []protocol.CompletionItem {
	if fc.atValue {
		return fieldValueCompletions(fc)
	}
	var items []protocol.CompletionItem
	kind := protocol.CompletionItemKindProperty
	for _, field := range fc.key.Fields {
		if fc.taken[field.Name] {
			continue
		}
		insert := field.Name
		if !strings.Contains(fc.lineText, ":") {
			insert += ": "
		}
		items = append(items, fieldItem(kind, field.Name, field.Doc, insert, renderFrontmatterFieldHover(fc.key, field), len(items)))
	}
	return items
}

func fieldValueCompletions(fc fieldContext) []protocol.CompletionItem {
	field, ok := fc.key.LookupField(fc.name)
	if !ok {
		return nil
	}
	items := make([]protocol.CompletionItem, 0, len(field.Options))
	separator := valueSeparator(fc.lineText, fc.col)
	for i, opt := range field.Options {
		items = append(items, fieldItem(protocol.CompletionItemKindEnumMember, opt.Value, opt.Doc,
			separator+opt.Value, renderFrontmatterFieldHover(fc.key, field), i))
	}
	return items
}

// fieldItem builds one item. SortText keeps the registry's order in clients
// that would otherwise sort by label.
func fieldItem(kind protocol.CompletionItemKind, label, detail, insert, doc string, order int) protocol.CompletionItem {
	sortText := fmt.Sprintf("%02d", order)
	return protocol.CompletionItem{
		Label:         label,
		Kind:          &kind,
		Detail:        &detail,
		InsertText:    &insert,
		SortText:      &sortText,
		Documentation: protocol.MarkupContent{Kind: protocol.MarkupKindMarkdown, Value: doc},
	}
}
