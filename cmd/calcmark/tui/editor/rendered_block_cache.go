package editor

import (
	"container/list"
	"strings"
)

// RenderedBlockCache memoizes glamour-rendered TextBlock content for the preview pane.
//
// The cache key is (blockID, content, width). On cache hit, the stored []string
// is returned directly. On miss, the block is rendered through glamour and stored.
//
// Safety: This struct is designed to be held as a *RenderedBlockCache pointer on
// the editor Model. Bubble Tea's View() receives a value copy of Model, so the
// pointer is shared. This is safe because:
//   - Bubble Tea guarantees single-goroutine execution for Update() and View()
//   - The cache is append-only on miss (never deletes during View())
//   - Clear() is only called from Update() (resetForNewDocument)
type RenderedBlockCache struct {
	entries  map[cacheKey]*cacheEntry
	order    *list.List // LRU order: oldest at Front, most recent at Back
	capacity int
	renderer *MarkdownRenderer
	width    int // width the renderer was created for
}

type cacheKey struct {
	blockID string
	content string
	width   int
}

type cacheEntry struct {
	lines []string
	elem  *list.Element
}

// NewRenderedBlockCache creates a cache with the given capacity.
func NewRenderedBlockCache(capacity int) *RenderedBlockCache {
	if capacity < 1 {
		capacity = 128
	}
	return &RenderedBlockCache{
		entries:  make(map[cacheKey]*cacheEntry, capacity),
		order:    list.New(),
		capacity: capacity,
	}
}

// Render returns glamour-rendered lines for a TextBlock. On cache hit, returns
// stored content. On miss, renders through glamour and caches the result.
//
// interpolatedLines are the TextBlock's InterpolatedSource() lines.
func (c *RenderedBlockCache) Render(blockID string, interpolatedLines []string, width int) []string {
	content := strings.Join(interpolatedLines, "\n")
	key := cacheKey{blockID: blockID, content: content, width: width}

	// Cache hit: move to back of LRU list in O(1) and return.
	if entry, ok := c.entries[key]; ok {
		c.order.MoveToBack(entry.elem)
		return entry.lines
	}

	// Cache miss: render through glamour.
	rendered := c.renderBlock(content, width)

	// Store in cache, evicting oldest if at capacity.
	if len(c.entries) >= c.capacity {
		c.evictOldest()
	}
	elem := c.order.PushBack(key)
	c.entries[key] = &cacheEntry{lines: rendered, elem: elem}

	return rendered
}

// Clear removes all cached entries and releases all retained strings.
// Called on new file open.
func (c *RenderedBlockCache) Clear() {
	clear(c.entries)
	c.order.Init()
}

// Len returns the number of cached entries.
func (c *RenderedBlockCache) Len() int {
	return len(c.entries)
}

// renderBlock renders a block of markdown text through glamour.
// Uses RenderBlock to preserve blank lines between headings and paragraphs.
// Falls back to raw lines on glamour failure.
func (c *RenderedBlockCache) renderBlock(content string, width int) []string {
	renderer := c.getRenderer(width)
	lines := renderer.RenderBlock(content)
	if len(lines) == 0 {
		return []string{""}
	}
	return lines
}

// getRenderer returns a cached MarkdownRenderer, creating one if the width changed.
func (c *RenderedBlockCache) getRenderer(width int) *MarkdownRenderer {
	if c.renderer != nil && c.width == width {
		return c.renderer
	}
	r, err := NewMarkdownRenderer(width)
	if err != nil {
		// Fallback: create with a reasonable default.
		r, _ = NewMarkdownRenderer(80)
	}
	c.renderer = r
	c.width = width
	return r
}

// nextFrame lets the renderer forget lines that are no longer drawn.
func (c *RenderedBlockCache) nextFrame() {
	if c != nil && c.renderer != nil {
		c.renderer.lines.nextFrame()
	}
}

// evictOldest removes the least recently used entry in O(1).
func (c *RenderedBlockCache) evictOldest() {
	front := c.order.Front()
	if front == nil {
		return
	}
	c.order.Remove(front)
	if oldest, ok := front.Value.(cacheKey); ok {
		delete(c.entries, oldest)
	}
}
