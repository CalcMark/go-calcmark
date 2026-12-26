package lsp

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

// DocumentRenderedParams is the payload for the calcmark/documentRendered notification.
type DocumentRenderedParams struct {
	URI  string `json:"uri"`
	HTML string `json:"html"`
	// Version is the document version the HTML was rendered from.
	// Omitted (0) only when the client never sent one.
	Version protocol.Integer `json:"version,omitempty"`
}

// renderedParams builds the calcmark/documentRendered payload for a snapshot.
func renderedParams(uri string, snap *DocumentSnapshot) DocumentRenderedParams {
	return DocumentRenderedParams{URI: uri, HTML: snap.HTML, Version: snap.Version}
}

// diagnosticsParams builds the publishDiagnostics payload for a snapshot,
// tagged with the document version it describes.
func diagnosticsParams(uri string, snap *DocumentSnapshot) protocol.PublishDiagnosticsParams {
	diags := make([]protocol.Diagnostic, 0, len(snap.Diagnostics))
	for _, d := range snap.Diagnostics {
		diags = append(diags, toLSPDiagnostic(d))
	}
	params := protocol.PublishDiagnosticsParams{URI: uri, Diagnostics: diags}
	if snap.Version != 0 {
		version := protocol.UInteger(snap.Version)
		params.Version = &version
	}
	return params
}

// textDocumentDidOpen handles the textDocument/didOpen notification.
func (s *Server) textDocumentDidOpen(ctx *glsp.Context, params *protocol.DidOpenTextDocumentParams) error {
	uri := params.TextDocument.URI
	source := params.TextDocument.Text
	debugLog("didOpen: uri=%s len=%d", uri, len(source))

	// Enforce document size limit
	if len(source) > maxDocumentSize {
		s.publishSingleDiagnostic(ctx, uri, specDoc.Diagnostic{
			Severity: "Error",
			Code:     "document_too_large",
			Message:  "document exceeds 1 MB size limit",
			DocLine:  1,
		})
		return nil
	}

	snap := s.evaluateAs(context.Background(), source, -1, modeForURI(uri))
	snap.Version = params.TextDocument.Version
	snap.HTML = s.renderHTML(snap)
	debugLog("didOpen: evaluated, diagnostics=%d", len(snap.Diagnostics))

	ds := &documentState{
		source:   source,
		snapshot: snap,
		version:  params.TextDocument.Version,
	}

	s.mu.Lock()
	old := s.documents[uri]
	s.documents[uri] = ds
	s.mu.Unlock()

	if old != nil {
		old.close()
	}

	s.publishDiagnostics(ctx, uri, snap)
	ctx.Notify("calcmark/documentRendered", renderedParams(uri, snap))
	debugLog("didOpen: published diagnostics")
	return nil
}

// textDocumentDidChange handles the textDocument/didChange notification.
func (s *Server) textDocumentDidChange(ctx *glsp.Context, params *protocol.DidChangeTextDocumentParams) error {
	uri := params.TextDocument.URI

	ds := s.getDocument(uri)
	if ds == nil {
		return nil
	}

	if len(params.ContentChanges) == 0 {
		return nil
	}

	source, ok := applyContentChanges(ds.getSource(), params.ContentChanges)
	if !ok {
		return nil
	}

	// Enforce document size limit
	if len(source) > maxDocumentSize {
		return nil
	}

	// Store source immediately so read-only requests (completion, hover,
	// signature help) always see the latest text — even during debounce.
	ds.mu.Lock()
	if ds.closed {
		ds.mu.Unlock()
		return nil
	}
	ds.source = source
	if ds.cancel != nil {
		ds.cancel()
		ds.cancel = nil
	}
	if ds.timer != nil {
		ds.timer.Stop()
		ds.timer = nil
	}
	ds.version = params.TextDocument.Version
	ds.mu.Unlock()

	s.scheduleEvaluation(ctx, uri, ds)

	return nil
}

// applyContentChanges folds LSP content change events into the current document
// text. Handles both full-document sync (TextDocumentContentChangeEventWhole)
// and incremental edits (TextDocumentContentChangeEvent) without panicking.
func applyContentChanges(current string, changes []any) (string, bool) {
	updated := current
	applied := false
	for _, raw := range changes {
		switch c := raw.(type) {
		case protocol.TextDocumentContentChangeEventWhole:
			updated = c.Text
			applied = true
		case protocol.TextDocumentContentChangeEvent:
			if c.Range == nil {
				updated = c.Text
			} else {
				updated = applyIncrementalEdit(updated, *c.Range, c.Text)
			}
			applied = true
		}
	}
	return updated, applied
}

// applyIncrementalEdit applies a single LSP range replacement to text,
// clamping out-of-bounds line and character positions safely.
func applyIncrementalEdit(text string, rng protocol.Range, replacement string) string {
	startOff := lspPositionToOffset(text, rng.Start)
	endOff := max(lspPositionToOffset(text, rng.End), startOff)
	return text[:startOff] + replacement + text[endOff:]
}

func lspPositionToOffset(text string, pos protocol.Position) int {
	targetLine := int(pos.Line)
	targetChar := int(pos.Character)

	line := 0
	lineStart := 0
	for i := 0; i < len(text) && line < targetLine; i++ {
		if text[i] == '\n' {
			line++
			lineStart = i + 1
		}
	}
	if line < targetLine {
		return len(text)
	}

	// Advance targetChar runes within the line (stopping at '\n' or EOF).
	off := lineStart
	chars := 0
	for off < len(text) && text[off] != '\n' && chars < targetChar {
		_, size := utf8.DecodeRuneInString(text[off:])
		off += size
		chars++
	}
	return off
}

// scheduleEvaluation (re)starts the debounce timer for uri. When it fires
// it evaluates the latest source with the latest caret line, then pushes
// diagnostics and calcmark/documentRendered.
func (s *Server) scheduleEvaluation(ctx *glsp.Context, uri string, ds *documentState) {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	if ds.closed {
		return
	}
	if ds.timer != nil {
		ds.timer.Stop()
	}
	gen := ds.evalGen + 1
	ds.evalGen = gen
	ds.timer = time.AfterFunc(debounceDelay, func() {
		ds.mu.RLock()
		if ds.closed || ds.evalGen != gen {
			ds.mu.RUnlock()
			return
		}
		source, version := ds.source, ds.version
		editLine := -1
		if ds.caretKnown {
			editLine = ds.caretLine
		}
		ds.mu.RUnlock()

		snap := s.evaluateAs(context.Background(), source, editLine, modeForURI(uri))
		snap.Version = version
		snap.HTML = s.renderHTML(snap)

		ds.notifyMu.Lock()
		defer ds.notifyMu.Unlock()

		ds.mu.Lock()
		if ds.closed || ds.evalGen != gen {
			ds.mu.Unlock()
			return
		}
		ds.snapshot = snap
		ds.mu.Unlock()

		s.publishDiagnostics(ctx, uri, snap)
		ctx.Notify("calcmark/documentRendered", renderedParams(uri, snap))
	})
}

// ActiveLineParams is the payload of the calcmark/activeLine notification
// an editor sends when the caret moves to another line.
type ActiveLineParams struct {
	URI string `json:"uri"`
	// Line is the 0-based document line holding the caret.
	Line int `json:"line"`
}

// caretMoveNeedsReevaluation reports whether moving the caret from prev to
// next (-1 for unknown) must re-evaluate: when the line left behind has a
// parse error, because it was held in its calc block for the caret and may
// now be text; and when either line is a frontmatter entry with no value,
// whose warning shows only while the caret is elsewhere.
func caretMoveNeedsReevaluation(snap *DocumentSnapshot, prev, next int) bool {
	if snap == nil || prev == next {
		return false
	}
	if missingValueOn(snap, prev) || missingValueOn(snap, next) {
		return true
	}
	if prev < 0 {
		return false
	}
	for _, d := range snap.Diagnostics {
		if d.Code == "parse_error" && d.DocLine == prev+1 {
			return true
		}
	}
	return false
}

// activeLine handles calcmark/activeLine.
func (s *Server) activeLine(ctx *glsp.Context, params ActiveLineParams) {
	ds := s.getDocument(params.URI)
	if ds == nil {
		return
	}
	prev := ds.setCaretLine(params.Line)
	if caretMoveNeedsReevaluation(ds.getSnapshot(), prev, params.Line) {
		s.scheduleEvaluation(ctx, params.URI, ds)
	}
}

// textDocumentDidClose handles the textDocument/didClose notification.
func (s *Server) textDocumentDidClose(_ *glsp.Context, params *protocol.DidCloseTextDocumentParams) error {
	uri := params.TextDocument.URI

	s.mu.Lock()
	ds, ok := s.documents[uri]
	if ok {
		delete(s.documents, uri)
	}
	s.mu.Unlock()

	if ok {
		ds.close()
	}

	return nil
}

// publishDiagnostics sends diagnostics to the client for the given document.
func (s *Server) publishDiagnostics(ctx *glsp.Context, uri string, snap *DocumentSnapshot) {
	ctx.Notify(protocol.ServerTextDocumentPublishDiagnostics, diagnosticsParams(uri, snap))
}

// publishSingleDiagnostic is a convenience to publish a single diagnostic without a full snapshot.
func (s *Server) publishSingleDiagnostic(ctx *glsp.Context, uri string, d specDoc.Diagnostic) {
	ctx.Notify(protocol.ServerTextDocumentPublishDiagnostics, protocol.PublishDiagnosticsParams{
		URI:         uri,
		Diagnostics: []protocol.Diagnostic{toLSPDiagnostic(d)},
	})
}

// toLSPDiagnostic converts a CalcMark diagnostic to an LSP diagnostic.
func toLSPDiagnostic(d specDoc.Diagnostic) protocol.Diagnostic {
	severity := toLSPSeverity(d.Severity)
	code := d.Code

	message := d.Message
	if d.Detailed != "" {
		message = d.Message + "\n" + d.Detailed
	}

	startLine := max(d.DocLine-1, 0)
	startChar := 0
	endLine := startLine
	endChar := 1000 // fallback: highlight whole line

	// Use precise column info when available (1-indexed → 0-indexed)
	if d.Column > 0 {
		startChar = d.Column - 1
	}
	if d.EndLine > 0 {
		endLine = d.EndLine - 1
	}
	if d.EndColumn > 0 {
		endChar = d.EndColumn - 1
	}

	data := d.Data
	if data == nil && quickFixCodes[code] {
		data = quickFixData{QuickFix: code}
	}

	return protocol.Diagnostic{
		Range: protocol.Range{
			Start: protocol.Position{Line: protocol.UInteger(startLine), Character: protocol.UInteger(startChar)},
			End:   protocol.Position{Line: protocol.UInteger(endLine), Character: protocol.UInteger(endChar)},
		},
		Severity: &severity,
		Code:     &protocol.IntegerOrString{Value: code},
		Source:   new(serverName),
		Message:  message,
		Data:     data,
	}
}

// toLSPSeverity maps CalcMark severity strings to LSP DiagnosticSeverity.
func toLSPSeverity(severity string) protocol.DiagnosticSeverity {
	switch strings.ToLower(severity) {
	case "error":
		return protocol.DiagnosticSeverityError
	case "warning":
		return protocol.DiagnosticSeverityWarning
	case "hint":
		return protocol.DiagnosticSeverityHint
	default:
		return protocol.DiagnosticSeverityInformation
	}
}
