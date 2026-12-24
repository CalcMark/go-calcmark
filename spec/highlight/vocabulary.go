package highlight

import (
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/CalcMark/go-calcmark/v2/spec/features"
	"github.com/CalcMark/go-calcmark/v2/spec/lexer"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
)

// conversionKeywords are the single words the language gives meaning to
// inside an expression (`5 GB as napkin`, `100 MB/s over 1 day`). It is
// hand-curated: the lexer's ReservedKeywords also hold control-flow words
// (`if`, `else`, `for`, ...) that mean nothing in an expression yet.
var conversionKeywords = []string{
	"and",
	"as",
	"at",
	"between", // v2.0 — `between A and B`
	"by",
	"compounded",
	"from",
	"in",
	"napkin",
	"not",
	"of",
	"or",
	"over",
	"per",
	"precise",
	"to",
	"with",
}

// ConversionKeywords returns the single-word expression vocabulary, sorted.
func ConversionKeywords() []string {
	return slices.Clone(conversionKeywords)
}

// Functions returns every function name a line can call, sorted: the
// canonical names and their synonyms (`average` and `mean` for `avg`).
func Functions() []string {
	names := map[string]struct{}{}
	for name := range types.FunctionSpecs {
		names[name] = struct{}{}
	}
	for _, f := range features.DefaultRegistry().ByCategory(features.CategoryFunction) {
		for _, synonym := range f.Synonyms {
			if synonym != "" {
				names[synonym] = struct{}{}
			}
		}
	}
	return slices.Sorted(maps.Keys(names))
}

// KeywordPhrases returns the conversion keywords and every date and period
// phrase, longest first so a caller can match greedily (`this fiscal
// quarter` before `this`), then alphabetical.
func KeywordPhrases() []string {
	phrases := map[string]struct{}{}
	for k := range lexer.DateKeywords {
		phrases[k] = struct{}{}
	}
	for k := range lexer.RelativeDateKeywords {
		phrases[k] = struct{}{}
	}
	for k := range lexer.ThreeWordDateKeywords {
		phrases[k] = struct{}{}
	}
	for _, k := range conversionKeywords {
		phrases[k] = struct{}{}
	}
	return slices.SortedFunc(maps.Keys(phrases), func(a, b string) int {
		if len(a) != len(b) {
			return len(b) - len(a)
		}
		return strings.Compare(a, b)
	})
}

// kindByWord maps each lower-case function name and keyword phrase to its
// kind. The vocabulary never changes at run time, so it is built once.
var kindByWord = sync.OnceValue(func() map[string]Kind {
	words := map[string]Kind{}
	for _, phrase := range KeywordPhrases() {
		words[phrase] = Keyword
	}
	for _, name := range Functions() {
		words[name] = Function
	}
	return words
})
