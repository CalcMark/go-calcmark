package lsp

import (
	"strings"
	"unicode/utf8"

	specDoc "github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/CalcMark/go-calcmark/v2/spec/lexer"
	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

// Semantic token type indices (order matters — must match legend registration).
const (
	semVariable = iota
	semNumber
	semFunction
	semKeyword
	semOperator
	semComment
	semType // for units
	semString
)

// Semantic token modifier bit flags.
const (
	semModDeclaration = 1 << iota
	semModDocumentation
)

// semanticTokenTypes is the ordered list registered in the legend.
var semanticTokenTypes = []string{
	"variable",
	"number",
	"function",
	"keyword",
	"operator",
	"comment",
	"type",
	"string",
}

// semanticTokenModifiers is the ordered list registered in the legend.
var semanticTokenModifiers = []string{
	"declaration",
	"documentation",
}

// SemanticTokensLegend returns the legend to register during initialize.
func SemanticTokensLegend() protocol.SemanticTokensLegend {
	return protocol.SemanticTokensLegend{
		TokenTypes:     semanticTokenTypes,
		TokenModifiers: semanticTokenModifiers,
	}
}

// textDocumentSemanticTokensFull handles the textDocument/semanticTokens/full request.
func (s *Server) textDocumentSemanticTokensFull(_ *glsp.Context, params *protocol.SemanticTokensParams) (*protocol.SemanticTokens, error) {
	ds := s.getDocument(params.TextDocument.URI)
	if ds == nil {
		debugLog("semanticTokens: no document for %s", params.TextDocument.URI)
		return nil, nil
	}

	snap := ds.getSnapshot()
	if snap == nil {
		debugLog("semanticTokens: no snapshot for %s", params.TextDocument.URI)
		return nil, nil
	}

	data := encodeSemanticTokens(snap)
	debugLog("semanticTokens: %s → %d values (source len=%d)", params.TextDocument.URI, len(data), len(snap.Source))
	if len(data) == 0 {
		return nil, nil
	}

	return &protocol.SemanticTokens{
		Data: data,
	}, nil
}

// lineIsProse returns, per 0-based source line, whether the snapshot's
// document put that line in a text block. Lines outside every block
// (frontmatter, or no document) are absent and fall back to the prefix
// heuristic. Flat-mode blocks are contiguous after the frontmatter, the
// same arithmetic the evaluator's blockLineOffset uses.
func lineIsProse(snap *DocumentSnapshot) map[int]bool {
	out := map[int]bool{}
	if snap.Document == nil {
		return out
	}
	line := 0
	if fm := snap.Document.GetFrontmatter(); fm != nil {
		line = fm.LineCount()
	}
	for _, node := range snap.Document.GetBlocks() {
		// Embedded documents place each block on its host line: fence
		// delimiters belong to no block.
		if node.HostLineOffset > 0 {
			line = node.HostLineOffset
		}
		_, isText := node.Block.(*specDoc.TextBlock)
		for range node.Block.Source() {
			out[line] = isText
			line++
		}
	}
	return out
}

// encodeSemanticTokens produces the LSP-encoded semantic token data from a snapshot.
// Each line takes the kind of the document block it sits in, so highlighting
// agrees with the rendered preview and the evaluator: text-block lines →
// one comment token, calc-block lines → lexer tokens. Lines outside any
// block fall back to the markdown-prefix heuristic.
func encodeSemanticTokens(snap *DocumentSnapshot) []protocol.UInteger {
	if snap.Source == "" {
		return nil
	}

	lines := strings.Split(snap.Source, "\n")
	prose := lineIsProse(snap)

	var data []protocol.UInteger
	prevLine := 0
	prevStart := 0

	for lineIdx, lineText := range lines {
		if strings.TrimSpace(lineText) == "" {
			continue
		}

		isProse, known := prose[lineIdx]
		if !known {
			isProse = isMarkdownLine(lineText)
		}
		if isProse {
			// Markdown line → single comment token spanning the line
			runeLen := utf8.RuneCountInString(lineText)
			deltaLine := lineIdx - prevLine

			data = append(data,
				protocol.UInteger(deltaLine),
				protocol.UInteger(0),
				protocol.UInteger(runeLen),
				protocol.UInteger(semComment),
				protocol.UInteger(semModDocumentation),
			)
			prevLine = lineIdx
			prevStart = 0
			continue
		}

		// Calc line → tokenize with the lexer
		tokens := tokenizeLine(lineText)
		assignMods := classifyAssignmentLHS(tokens)
		lineBytes := []byte(lineText)
		for i, tok := range tokens {
			tokenType, tokenMod, ok := mapTokenType(tok)
			if !ok {
				continue
			}
			if extra, has := assignMods[i]; has {
				tokenMod |= extra
			}

			// QUANTITY tokens span "number unit" (e.g., "5 GB") — split into
			// two semantic tokens so the number and unit get different colors.
			if tok.Type == lexer.QUANTITY {
				numEnd, unitStart := splitQuantityOffsets(lineBytes, tok.StartPos, tok.EndPos)
				if numEnd > tok.StartPos && unitStart < tok.EndPos {
					prevLine, prevStart = emitToken(&data, lineIdx, prevLine, prevStart,
						runeCount(lineBytes, tok.StartPos), runeCount(lineBytes, numEnd),
						semNumber, tokenMod)
					prevLine, prevStart = emitToken(&data, lineIdx, prevLine, prevStart,
						runeCount(lineBytes, unitStart), runeCount(lineBytes, tok.EndPos),
						semType, 0)
					continue
				}
			}

			startChar := runeCount(lineBytes, tok.StartPos)
			endChar := runeCount(lineBytes, tok.EndPos)
			length := endChar - startChar
			if length <= 0 {
				continue
			}

			deltaLine := lineIdx - prevLine
			deltaStart := startChar
			if deltaLine == 0 {
				deltaStart = startChar - prevStart
				if deltaStart < 0 {
					continue
				}
			}

			data = append(data,
				protocol.UInteger(deltaLine),
				protocol.UInteger(deltaStart),
				protocol.UInteger(length),
				protocol.UInteger(tokenType),
				protocol.UInteger(tokenMod),
			)
			prevLine = lineIdx
			prevStart = startChar
		}
	}

	return data
}

// tokenizeLine lexes a single line, ignoring errors (best-effort for highlighting).
func tokenizeLine(line string) []lexer.Token {
	l := lexer.NewLexer(line)
	tokens, _ := l.Tokenize()
	// Filter out NEWLINE and EOF
	var result []lexer.Token
	for _, tok := range tokens {
		if tok.Type == lexer.NEWLINE || tok.Type == lexer.EOF {
			continue
		}
		result = append(result, tok)
	}
	return result
}

// mapTokenType maps a lexer token type to a semantic token type index and modifier bitmask.
// Returns (type, modifiers, ok). ok=false means skip this token.
func mapTokenType(tok lexer.Token) (int, int, bool) {
	switch tok.Type {
	// Variable/identifier
	case lexer.IDENTIFIER:
		return semVariable, 0, true

	// Numbers (all numeric forms)
	case lexer.NUMBER, lexer.NUMBER_PERCENT, lexer.NUMBER_K, lexer.NUMBER_M,
		lexer.NUMBER_B, lexer.NUMBER_T, lexer.NUMBER_SCI, lexer.FRACTION,
		lexer.BOOLEAN:
		return semNumber, 0, true

	// Currency
	case lexer.CURRENCY, lexer.CURRENCY_SYM, lexer.CURRENCY_CODE:
		return semNumber, 0, true

	// QUANTITY is handled specially in encodeSemanticTokens (split into number + unit)
	case lexer.QUANTITY:
		return semNumber, 0, true

	// Functions
	case lexer.FUNC_AVG, lexer.FUNC_SQRT, lexer.FUNC_SUM, lexer.FUNC_NUMBER,
		lexer.FUNC_AVERAGE_OF, lexer.FUNC_SQUARE_ROOT_OF, lexer.FUNC_SUM_OF:
		return semFunction, 0, true

	// Keywords
	case lexer.AS, lexer.AT, lexer.FROM, lexer.IN, lexer.OF, lexer.PER,
		lexer.OVER, lexer.WITH, lexer.NAPKIN, lexer.TILDE, lexer.PRECISE, lexer.DOWNTIME,
		lexer.IF, lexer.THEN, lexer.ELSE, lexer.ELIF, lexer.END, lexer.FOR,
		lexer.WHILE, lexer.RETURN, lexer.BREAK, lexer.CONTINUE, lexer.LET, lexer.CONST,
		lexer.AND, lexer.OR, lexer.NOT:
		return semKeyword, 0, true

	// Date keywords
	case lexer.DATE_TODAY, lexer.DATE_TOMORROW, lexer.DATE_YESTERDAY,
		lexer.DATE_THIS_WEEK, lexer.DATE_THIS_MONTH, lexer.DATE_THIS_YEAR,
		lexer.DATE_NEXT_WEEK, lexer.DATE_NEXT_MONTH, lexer.DATE_NEXT_YEAR,
		lexer.DATE_LAST_WEEK, lexer.DATE_LAST_MONTH, lexer.DATE_LAST_YEAR,
		lexer.DATE_LITERAL, lexer.DURATION_LITERAL:
		return semKeyword, 0, true

	// Operators
	case lexer.PLUS, lexer.MINUS, lexer.MULTIPLY, lexer.DIVIDE,
		lexer.MODULUS, lexer.EXPONENT,
		lexer.GREATER_THAN, lexer.LESS_THAN, lexer.GREATER_EQUAL,
		lexer.LESS_EQUAL, lexer.EQUAL, lexer.NOT_EQUAL:
		return semOperator, 0, true

	// Assignment operator — the LHS identifier gets declaration modifier
	// but the = itself is an operator
	case lexer.ASSIGN:
		return semOperator, 0, true

	default:
		return 0, 0, false
	}
}

// emitToken appends a semantic token to data and returns updated prevLine/prevStart.
func emitToken(data *[]protocol.UInteger, lineIdx, prevLine, prevStart, startChar, endChar, tokenType, tokenMod int) (int, int) {
	length := endChar - startChar
	if length <= 0 {
		return prevLine, prevStart
	}
	deltaLine := lineIdx - prevLine
	deltaStart := startChar
	if deltaLine == 0 {
		deltaStart = startChar - prevStart
		if deltaStart < 0 {
			return prevLine, prevStart
		}
	}
	*data = append(*data,
		protocol.UInteger(deltaLine),
		protocol.UInteger(deltaStart),
		protocol.UInteger(length),
		protocol.UInteger(tokenType),
		protocol.UInteger(tokenMod),
	)
	return lineIdx, startChar
}

// splitQuantityOffsets finds the boundary between the numeric and unit parts
// of a QUANTITY token (e.g., "5 GB" → number ends at space, unit starts after).
// Returns (numEndByte, unitStartByte) within the line.
func splitQuantityOffsets(lineBytes []byte, start, end int) (int, int) {
	for i := start; i < end; i++ {
		if lineBytes[i] == ' ' || lineBytes[i] == '\t' {
			numEnd := i
			unitStart := i + 1
			for unitStart < end && (lineBytes[unitStart] == ' ' || lineBytes[unitStart] == '\t') {
				unitStart++
			}
			return numEnd, unitStart
		}
	}
	return end, end // no split found
}

// runeCount returns the number of runes in b[:byteOffset].
// Converts a byte offset to a rune (character) position for LSP.
func runeCount(b []byte, byteOffset int) int {
	if byteOffset < 0 {
		return 0
	}
	if byteOffset > len(b) {
		byteOffset = len(b)
	}
	return utf8.RuneCount(b[:byteOffset])
}

// classifyAssignmentLHS post-processes tokens to add declaration modifier
// to the variable on the left-hand side of an assignment.
// This is called on a per-line token list.
func classifyAssignmentLHS(tokens []lexer.Token) map[int]int {
	mods := make(map[int]int)
	// Pattern: IDENTIFIER followed by ASSIGN → declaration
	for i := 0; i+1 < len(tokens); i++ {
		if tokens[i].Type == lexer.IDENTIFIER && tokens[i+1].Type == lexer.ASSIGN {
			mods[i] = semModDeclaration
		}
	}
	return mods
}
