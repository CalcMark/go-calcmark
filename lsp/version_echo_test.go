package lsp

import (
	"testing"
)

// Every server push about a document says which document version it
// describes. Editors evaluate on a debounce, so an answer can arrive
// after the user has typed again; with the version an editor can drop a
// stale answer instead of flashing an old classification for a frame.

func TestRenderedParamsCarryDocumentVersion(t *testing.T) {
	snap := &DocumentSnapshot{Source: "a = 1", HTML: "<p>a</p>", Version: 7}
	got := renderedParams("file:///doc.cm", snap)
	if got.Version != 7 {
		t.Errorf("Version = %d, want 7", got.Version)
	}
	if got.URI != "file:///doc.cm" || got.HTML != "<p>a</p>" {
		t.Errorf("URI/HTML = %q/%q, want the snapshot's", got.URI, got.HTML)
	}
}

func TestDiagnosticsParamsCarryDocumentVersion(t *testing.T) {
	snap := &DocumentSnapshot{Source: "a = 1", Version: 3}
	got := diagnosticsParams("file:///doc.cm", snap)
	if got.Version == nil || *got.Version != 3 {
		t.Errorf("Version = %v, want 3", got.Version)
	}
}
