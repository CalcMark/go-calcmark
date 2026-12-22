package lexer

import "fmt"

// Security limits to prevent DOS attacks
const (
	// MaxIdentifierLength limits identifier length
	// Example: prevents extremely long variable names
	MaxIdentifierLength = 256

	// MaxNumberLength limits number literal length
	// Example: prevents pathological number parsing
	MaxNumberLength = 100
)

// LimitError reports a literal or name longer than the lexer allows.
type LimitError struct {
	Message string
	Limit   string // the constant that was exceeded, such as "MaxNumberLength"
	Actual  int    // the length reached
	Line    int
	Column  int
}

// LexerSecurityError is the earlier name of LimitError.
type LexerSecurityError = LimitError

func (e *LimitError) Error() string {
	return e.Unwrap().Error()
}

// Unwrap lets callers that look for a *LexerError find one.
func (e *LimitError) Unwrap() error {
	return &LexerError{Message: e.Message, Line: e.Line, Column: e.Column}
}

// recordLimit notes a literal or name over its limit. Tokenize reports it,
// so the readers that call this need no error result of their own. A
// lookahead can read the same text twice; it is noted once.
func (l *Lexer) recordLimit(err *LimitError) {
	if n := len(l.limitErrs); n > 0 && *l.limitErrs[n-1] == *err {
		return
	}
	l.limitErrs = append(l.limitErrs, err)
}

// checkNumberLength records a LimitError when the number literal running from
// startPos to the current position is too long. Underscores do not count, and
// neither does a unit, which callers read afterwards.
func (l *Lexer) checkNumberLength(startPos int) {
	length := 0
	for _, r := range l.text[startPos:l.pos] {
		if r != '_' {
			length++
		}
	}
	if length <= MaxNumberLength {
		return
	}
	l.recordLimit(&LimitError{
		Message: fmt.Sprintf("number literal exceeds maximum length of %d characters", MaxNumberLength),
		Limit:   "MaxNumberLength",
		Actual:  length,
		Line:    l.lineAt(startPos),
		Column:  l.colAt(startPos),
	})
}
