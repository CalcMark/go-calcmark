package editor

import (
	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
)

// memo remembers the results of a pure function between frames. It keeps what
// the last frames asked for and forgets the rest: once a frame has added more
// than limit entries, the next one starts a new generation, and anything not
// asked for again before the generation after that is dropped. A document with
// more lines than limit therefore still finds every line it drew last time.
type memo[K comparable, V any] struct {
	current, previous map[K]V
	limit             int
}

func newMemo[K comparable, V any](limit int) memo[K, V] {
	return memo[K, V]{current: make(map[K]V), limit: limit}
}

// get returns the value for key, calling compute only when it isn't remembered.
func (c *memo[K, V]) get(key K, compute func() V) V {
	if v, ok := c.current[key]; ok {
		return v
	}
	v, ok := c.previous[key]
	if !ok {
		v = compute()
	}
	c.current[key] = v
	return v
}

// nextFrame starts a new generation when the current one is full.
func (c *memo[K, V]) nextFrame() {
	if len(c.current) > c.limit {
		c.previous, c.current = c.current, make(map[K]V, len(c.current))
	}
}

func (c *memo[K, V]) clear() {
	clear(c.current)
	c.previous = nil
}

// maxRememberedLines is how many lines each memo holds before it starts
// forgetting the ones no longer drawn.
const maxRememberedLines = 4096

// frameMemo holds what a frame needs for every line of the document but that
// only changes with the line itself. Without it each key press formats and
// styles the whole document again.
//
// It is shared by pointer between the value copies of Model, which is safe
// because Bubble Tea runs Update and View on one goroutine.
type frameMemo struct {
	values    memo[types.Type, string]    // result as shown, until the next evaluation
	refs      memo[ast.Node, []string]    // variables a statement reads
	calcLines memo[calcLineKey, []string] // styled and wrapped preview of a calculation
}

// calcLineKey is everything the look of an evaluated calculation depends on.
type calcLineKey struct {
	varName, value, err, blockedBy, note string
	changed, blocked, scaled, converted  bool
	width                                int
	mode                                 PreviewMode
}

func newFrameMemo() *frameMemo {
	return &frameMemo{
		values:    newMemo[types.Type, string](maxRememberedLines),
		refs:      newMemo[ast.Node, []string](maxRememberedLines),
		calcLines: newMemo[calcLineKey, []string](maxRememberedLines),
	}
}

// text returns a result as shown, formatting it only the first time.
func (f *frameMemo) text(t types.Type, format func(types.Type) string) string {
	if f == nil {
		return format(t)
	}
	return f.values.get(t, func() string { return format(t) })
}

// references returns the variables a statement reads.
func (f *frameMemo) references(stmt ast.Node) []string {
	if f == nil || stmt == nil {
		return document.ExtractStatementReferences(stmt)
	}
	return f.refs.get(stmt, func() []string { return document.ExtractStatementReferences(stmt) })
}

// evaluated forgets the results on show. Evaluation may change a value in
// place (scale and convert_to do), so a remembered text could be out of date.
func (f *frameMemo) evaluated() {
	if f != nil {
		f.values.clear()
		f.refs.clear()
	}
}

func (f *frameMemo) nextFrame() {
	if f == nil {
		return
	}
	f.values.nextFrame()
	f.refs.nextFrame()
	f.calcLines.nextFrame()
}

func (f *frameMemo) clear() {
	if f == nil {
		return
	}
	f.values.clear()
	f.refs.clear()
	f.calcLines.clear()
}
