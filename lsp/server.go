package lsp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/CalcMark/go-calcmark/v2/format"
	implDoc "github.com/CalcMark/go-calcmark/v2/impl/document"
	"github.com/CalcMark/go-calcmark/v2/impl/embedded"
	specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/tliron/glsp"

	protocol "github.com/tliron/glsp/protocol_3_16"
)

var serverVersionStr = "0.1.0"

const (
	serverName = "calcmark-lsp"

	// maxDocumentSize is the maximum document size the LSP server will process.
	maxDocumentSize = 1 * 1024 * 1024 // 1 MB

	// evalTimeout is the maximum time allowed for a single evaluation.
	evalTimeout = 1 * time.Second

	// debounceDelay is the delay before triggering re-evaluation after a change.
	debounceDelay = 150 * time.Millisecond
)

// DocumentSnapshot holds the immutable evaluation results for a document.
// Request handlers read from the latest snapshot without locks.
type DocumentSnapshot struct {
	Source      string
	Document    *specDoc.Document
	Evaluator   *implDoc.Evaluator
	Diagnostics []specDoc.Diagnostic
	HTML        string
	// Version is the client's document version this snapshot was built
	// from (textDocument version). Echoed on every push so a client can
	// drop answers about text it has already replaced.
	Version protocol.Integer

	// missing holds the frontmatter entries with no value, including one the
	// caret is on, which isn't in Diagnostics yet.
	missing []specDoc.FrontmatterProblem
}

// documentState holds the mutable state for a single open document.
type documentState struct {
	mu       sync.RWMutex
	notifyMu sync.Mutex // serializes timer notifications with close()
	snapshot *DocumentSnapshot
	source   string             // latest source text (updated immediately, not debounced)
	cancel   context.CancelFunc // cancel in-flight evaluation
	timer    *time.Timer        // debounce timer
	version  protocol.Integer   // latest client document version
	evalGen  uint64             // monotonic generation incremented on each scheduled eval
	closed   bool               // true once document is closed, replaced, or server shuts down

	// caretLine is the 0-based document line holding the caret, as last
	// reported by calcmark/activeLine; caretKnown is false until then.
	caretLine  int
	caretKnown bool
}

// close marks the document state closed, cancels any in-flight work, stops
// any pending debounce timer, and waits for any in-flight notification to
// finish so no notifications can fire after close returns.
func (ds *documentState) close() {
	ds.notifyMu.Lock()
	defer ds.notifyMu.Unlock()

	ds.mu.Lock()
	ds.closed = true
	if ds.cancel != nil {
		ds.cancel()
		ds.cancel = nil
	}
	if ds.timer != nil {
		ds.timer.Stop()
		ds.timer = nil
	}
	ds.mu.Unlock()
}

// editingLine returns the caret's 0-based line, or -1 if unknown.
func (ds *documentState) editingLine() int {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	if !ds.caretKnown {
		return -1
	}
	return ds.caretLine
}

// setCaretLine records the caret line and returns the previous one (-1 if unknown).
func (ds *documentState) setCaretLine(line int) int {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	prev := -1
	if ds.caretKnown {
		prev = ds.caretLine
	}
	ds.caretLine, ds.caretKnown = line, true
	return prev
}

func (ds *documentState) getSnapshot() *DocumentSnapshot {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	return ds.snapshot
}

func (ds *documentState) setSnapshot(snap *DocumentSnapshot) {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	ds.snapshot = snap
}

// getSource returns the latest source text (always up-to-date, even during debounce).
func (ds *documentState) getSource() string {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	return ds.source
}

func (ds *documentState) setSource(src string) {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	ds.source = src
}

// Server is the CalcMark LSP server.
type Server struct {
	handler protocol.Handler
	// wire is the handler a transport serves: the protocol.Handler with the
	// intercepts in handler_wrap.go. See transport.go and local.go.
	wire          *interceptingHandler
	log           logger
	htmlFormatter format.HTMLFormatter

	mu        sync.RWMutex
	documents map[string]*documentState // URI -> state
}

// NewServer creates a new CalcMark LSP server.
func NewServer() *Server {
	s := &Server{
		documents: make(map[string]*documentState),
		log:       newLogger(),
	}

	s.handler = protocol.Handler{
		CancelRequest: s.cancelRequest,
		Initialize:    s.initialize,
		Initialized:   s.initialized,
		Shutdown:      s.shutdown,
		SetTrace:      s.setTrace,

		TextDocumentDidOpen:   s.textDocumentDidOpen,
		TextDocumentDidChange: s.textDocumentDidChange,
		TextDocumentDidClose:  s.textDocumentDidClose,

		TextDocumentCompletion:         s.textDocumentCompletion,
		TextDocumentSignatureHelp:      s.textDocumentSignatureHelp,
		TextDocumentHover:              s.textDocumentHover,
		TextDocumentDefinition:         s.textDocumentDefinition,
		TextDocumentDocumentSymbol:     s.textDocumentDocumentSymbol,
		TextDocumentSemanticTokensFull: s.textDocumentSemanticTokensFull,
		TextDocumentCodeAction:         s.textDocumentCodeAction,

		// Frontmatter mutation commands (`calcmark.frontmatter.*`)
		// dispatch through this single handler. See
		// lsp/frontmatter_commands.go for the per-command logic and
		// the WorkspaceEdit shape returned.
		WorkspaceExecuteCommand: s.executeCommand,
	}

	// Wrap the handler so textDocument/signatureHelp can return our extended
	// wire shape with per-parameter `data`. See lsp/handler_wrap.go.
	s.wire = &interceptingHandler{inner: &s.handler, server: s}

	return s
}

// initialize handles the LSP initialize request.
func (s *Server) initialize(_ *glsp.Context, params *protocol.InitializeParams) (any, error) {
	if params.ClientInfo != nil {
		s.log.Infof("client: %s", params.ClientInfo.Name)
	}

	syncKind := protocol.TextDocumentSyncKindFull

	return protocol.InitializeResult{
		Capabilities: protocol.ServerCapabilities{
			TextDocumentSync: &protocol.TextDocumentSyncOptions{
				OpenClose: boolPtr(true),
				Change:    &syncKind,
			},
			CompletionProvider: &protocol.CompletionOptions{
				TriggerCharacters: []string{},
			},
			SignatureHelpProvider: &protocol.SignatureHelpOptions{
				TriggerCharacters:   []string{"(", ","},
				RetriggerCharacters: []string{","},
			},
			HoverProvider:          &protocol.HoverOptions{},
			DefinitionProvider:     &protocol.DefinitionOptions{},
			DocumentSymbolProvider: &protocol.DocumentSymbolOptions{},
			CodeActionProvider: &protocol.CodeActionOptions{
				CodeActionKinds: []protocol.CodeActionKind{
					protocol.CodeActionKindQuickFix,
				},
			},
			SemanticTokensProvider: &protocol.SemanticTokensOptions{
				Legend: SemanticTokensLegend(),
				Full:   true,
			},
		},
		ServerInfo: &protocol.InitializeResultServerInfo{
			Name:    serverName,
			Version: &serverVersionStr,
		},
	}, nil
}

// initialized handles the LSP initialized notification.
func (s *Server) initialized(_ *glsp.Context, _ *protocol.InitializedParams) error {
	return nil
}

// shutdown handles the LSP shutdown request.
func (s *Server) shutdown(_ *glsp.Context) error {
	// Collect and close all open document states without holding s.mu.
	s.mu.Lock()
	states := make([]*documentState, 0, len(s.documents))
	for _, ds := range s.documents {
		states = append(states, ds)
	}
	clear(s.documents)
	s.mu.Unlock()

	for _, ds := range states {
		ds.close()
	}
	return nil
}

// cancelRequest handles the LSP $/cancelRequest notification (no-op).
func (s *Server) cancelRequest(_ *glsp.Context, _ *protocol.CancelParams) error {
	return nil
}

// setTrace handles the LSP $/setTrace notification.
func (s *Server) setTrace(_ *glsp.Context, _ *protocol.SetTraceParams) error {
	return nil
}

// getDocument returns the document state for the given URI.
func (s *Server) getDocument(uri string) *documentState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.documents[uri]
}

// evaluate parses and evaluates a document, producing an immutable snapshot.
// It wraps evaluation in a recover() to ensure the LSP server never crashes.
func (s *Server) evaluate(source string) *DocumentSnapshot {
	return s.evaluateEditing(source, -1)
}

// evaluateEditing is evaluate with the caret on editingLine (0-based
// document line, -1 for none): an unfinished assignment on that line
// stays in its calc block (specDoc.NewDocumentEditing).
func (s *Server) evaluateEditing(source string, editingLine int) *DocumentSnapshot {
	return s.evaluateAs(source, editingLine, "")
}

// modeForURI is the mode a document's file type forces: a markdown file
// is always embedded (spec: embedded and freeform modes). Any other type
// returns "", which reads calcmark.mode from the source.
func modeForURI(uri string) specDoc.Mode {
	lower := strings.ToLower(uri)
	if strings.HasSuffix(lower, ".md") || strings.HasSuffix(lower, ".markdown") {
		return specDoc.ModeEmbedded
	}
	return ""
}

// evaluateAs is evaluateEditing in mode ("" reads calcmark.mode).
func (s *Server) evaluateAs(source string, editingLine int, mode specDoc.Mode) *DocumentSnapshot {
	snap := &DocumentSnapshot{Source: source}

	defer func() {
		if r := recover(); r != nil {
			s.log.Errorf("panic during evaluation: %v", r)
			// Return partial snapshot with a diagnostic about the panic
			snap.Diagnostics = append(snap.Diagnostics, specDoc.Diagnostic{
				Severity: "Error",
				Code:     "internal_error",
				Message:  fmt.Sprintf("internal error: %v", r),
				DocLine:  1,
			})
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), evalTimeout)
	defer cancel()

	doc, err := embedded.ParseDocumentInMode(source, editingLine, mode)
	var badSettings *specDoc.FrontmatterError
	if errors.As(err, &badSettings) {
		snap.missing = badSettings.Missing
		snap.Diagnostics = append(snap.Diagnostics, wrongEntryDiagnostics(badSettings.Problems)...)
		snap.Diagnostics = append(snap.Diagnostics, noValueDiagnostics(snap.missing, editingLine)...)
		return snap
	}
	if err != nil {
		snap.Diagnostics = append(snap.Diagnostics, specDoc.Diagnostic{
			Severity: "Error",
			Code:     "parse_error",
			Message:  err.Error(),
			DocLine:  1,
		})
		return snap
	}
	snap.Document = doc
	if fm := doc.GetFrontmatter(); fm != nil {
		snap.missing = fm.Missing
	}

	if !s.runEvaluation(ctx, snap, doc) {
		return snap
	}
	snap.Diagnostics = append(snap.Diagnostics, collectSuggestions(snap)...)
	snap.Diagnostics = append(snap.Diagnostics, frontmatterNamespaceDiagnostics(doc.GetFrontmatter())...)
	snap.Diagnostics = append(snap.Diagnostics, noValueDiagnostics(snap.missing, editingLine)...)
	if mode == "" {
		mode = embedded.ModeOf(source)
	}
	snap.Diagnostics = append(snap.Diagnostics, islandDiagnostics(source, mode)...)

	return snap
}

// runEvaluation evaluates doc into snap and collects its blocks' diagnostics.
// It reports false, with a timeout diagnostic, when ctx ended first.
func (s *Server) runEvaluation(ctx context.Context, snap *DocumentSnapshot, doc *specDoc.Document) bool {
	eval := implDoc.NewEvaluator()
	err := eval.EvaluateContext(ctx, doc)
	snap.Evaluator = eval

	for _, node := range doc.GetBlocks() {
		switch b := node.Block.(type) {
		case *specDoc.CalcBlock:
			snap.Diagnostics = append(snap.Diagnostics, b.Diagnostics()...)
		case *specDoc.TextBlock:
			snap.Diagnostics = append(snap.Diagnostics, b.Diagnostics()...)
		}
	}

	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		snap.Diagnostics = append(snap.Diagnostics, specDoc.Diagnostic{
			Severity: "Warning",
			Code:     "timeout",
			Message:  "evaluation timed out",
			DocLine:  1,
		})
		return false
	}
	return true
}

// renderHTML renders the document in the snapshot to HTML using the preview
// template (content-only fragment, no <html>/<head>/<body> wrapper).
// Returns empty string if the snapshot has no parsed document.
func (s *Server) renderHTML(snap *DocumentSnapshot) string {
	if snap.Document == nil {
		return ""
	}
	var buf bytes.Buffer
	opts := format.Options{Template: format.PreviewHTMLTemplate()}
	if err := s.htmlFormatter.Format(&buf, snap.Document, opts); err != nil {
		s.log.Errorf("HTML render failed: %v", err)
		return ""
	}
	return buf.String()
}

func boolPtr(b bool) *bool { return &b }
