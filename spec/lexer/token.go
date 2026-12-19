// Package lexer implements the CalcMark lexer/tokenizer
package lexer

import "fmt"

// TokenType represents the type of a token
type TokenType int

const (
	// Literals
	NUMBER   TokenType = iota
	CURRENCY           // DEPRECATED: Use QUANTITY (kept for backward compatibility)
	QUANTITY           // Unified type for numbers with units (currency, measurements, etc.)
	BOOLEAN
	IDENTIFIER

	// Currency (split for parser)
	CURRENCY_SYM  // $
	CURRENCY_CODE // USD

	// Multiplier Numbers (for gocc integration)
	NUMBER_PERCENT // 5%
	NUMBER_K       // 12k
	NUMBER_M       // 1.2M
	NUMBER_B       // 5B
	NUMBER_T       // 2.5T
	NUMBER_SCI     // 1.2e10, 4.5e-7
	FRACTION       // 1/3, 7/8 (no spaces around /)

	// Operators
	PLUS
	MINUS
	MULTIPLY
	DIVIDE
	MODULUS
	EXPONENT
	ASSIGN
	// Comparison operators
	GREATER_THAN
	LESS_THAN
	GREATER_EQUAL
	LESS_EQUAL
	EQUAL
	NOT_EQUAL

	// Logical operators (Go spec compliant)
	// See: https://go.dev/ref/spec#Logical_operators
	AND // "and"
	OR  // "or"
	NOT // "not"

	// Grouping
	LPAREN
	RPAREN

	// Punctuation
	COMMA   // ","
	DOT     // "." - for qualified names
	AT_SIGN // "@" - for directive references (@scale, @globals.name)
	TILDE   // "~" - estimate prefix: "~1200" is "1200 as napkin"

	// Reserved keywords for future control flow
	IF
	THEN
	ELSE
	ELIF
	END
	FOR

	// Keywords for natural language constructs
	AS       // "as" - for conversions like "as napkin"
	AT       // "at" - capacity planning: "10 TB at 2 TB per disk"
	FROM     // "from" - for date expressions: "2 days from today"
	IN       // "in" - for unit conversions: "10 meters in feet"
	NAPKIN   // "napkin" - for human-readable number formatting (e.g., "1234567 as napkin")
	PRECISE  // "precise" - for full-precision display (e.g., "1 second as hour as precise")
	OF       // "of" - for percentage expressions: "10% of 200"
	PER      // "per" - rate expressions: "100 MB per second"
	OVER     // "over" - rate accumulation: "100 MB/s over 1 day"
	WITH     // "with" - capacity planning: "10000 req/s with 450 req/s capacity" (legacy)
	DOWNTIME // "downtime" - for availability (e.g., "99.9% downtime per month")

	WHILE
	RETURN
	BREAK
	CONTINUE
	LET
	CONST

	// Reserved function names (cannot be used as variables)
	FUNC_AVG    // "avg" - canonical name
	FUNC_SQRT   // "sqrt" - canonical name
	FUNC_SUM    // "sum" - canonical name
	FUNC_NUMBER // "number" - canonical name

	// Multi-token function keywords (aliases)
	FUNC_AVERAGE_OF     // "average of" → maps to "avg"
	FUNC_SQUARE_ROOT_OF // "square root of" → maps to "sqrt"
	FUNC_SUM_OF         // "sum of" → maps to "sum"

	// Date keywords
	DATE_TODAY     // "today"
	DATE_TOMORROW  // "tomorrow"
	DATE_YESTERDAY // "yesterday"

	// Relative date keywords
	DATE_THIS_WEEK  // "this week"
	DATE_THIS_MONTH // "this month"
	DATE_THIS_YEAR  // "this year"
	DATE_NEXT_WEEK  // "next week"
	DATE_NEXT_MONTH // "next month"
	DATE_NEXT_YEAR  // "next year"
	DATE_LAST_WEEK  // "last week"
	DATE_LAST_MONTH // "last month"
	DATE_LAST_YEAR  // "last year"

	// Weekday keywords
	DATE_WEEKDAY      // bare "Friday" (shorthand for "this Friday")
	DATE_THIS_WEEKDAY // "this Friday"
	DATE_NEXT_WEEKDAY // "next Friday"
	DATE_LAST_WEEKDAY // "last Friday"

	// Relative month keywords
	DATE_THIS_MONTH_NAME // "this April"
	DATE_NEXT_MONTH_NAME // "next April"
	DATE_LAST_MONTH_NAME // "last April"

	// Notation tokens (prefix + number)
	CALENDAR_QUARTER_LITERAL // Q1-Q4
	FISCAL_QUARTER_LITERAL   // FQ1-FQ4
	FISCAL_YEAR_LITERAL      // FY26, FY2026
	CALENDAR_YEAR_LITERAL    // CY26, CY2026

	// Duration modifier keywords
	AGO // "ago" — as in "2 weeks ago"

	// Period modifier keywords
	START_OF  // "start of" — explicit form of "this quarter" (resolves to first day)
	END_OF    // "end of" — as in "end of this quarter" (resolves to last day)
	BETWEEN   // "between" — `between A and B` constructs a custom Period (v2.0)
	LENGTH_OF // "length of" — `length of <Period>` returns Duration (v2.0)
	DAYS_IN   // "days in" — `days in <Period>` returns Number (v2.0)

	// Quarter keywords
	DATE_THIS_QUARTER // "this quarter"
	DATE_NEXT_QUARTER // "next quarter"
	DATE_LAST_QUARTER // "last quarter"

	// Fiscal keywords (three-word phrases)
	DATE_THIS_FISCAL_QUARTER // "this fiscal quarter"
	DATE_NEXT_FISCAL_QUARTER // "next fiscal quarter"
	DATE_LAST_FISCAL_QUARTER // "last fiscal quarter"
	DATE_THIS_FISCAL_YEAR    // "this fiscal year"
	DATE_NEXT_FISCAL_YEAR    // "next fiscal year"
	DATE_LAST_FISCAL_YEAR    // "last fiscal year"

	// Date/Duration literals (combined by lexer)
	DATE_LITERAL     // "Dec 12", "December 25 2025"
	DURATION_LITERAL // "2 days", "3 weeks and 4 days"

	// Special
	NEWLINE
	EOF
	ERROR // Security/syntax error token
)

// String returns the string representation of a TokenType
func (tt TokenType) String() string {
	switch tt {
	case NUMBER:
		return "NUMBER"
	case NUMBER_PERCENT:
		return "NUMBER_PERCENT"
	case NUMBER_K:
		return "NUMBER_K"
	case NUMBER_M:
		return "NUMBER_M"
	case NUMBER_B:
		return "NUMBER_B"
	case NUMBER_T:
		return "NUMBER_T"
	case NUMBER_SCI:
		return "NUMBER_SCI"
	case FRACTION:
		return "FRACTION"
	case CURRENCY_SYM:
		return "CURRENCY_SYM"
	case CURRENCY_CODE:
		return "CURRENCY_CODE"
	case CURRENCY:
		return "CURRENCY"
	case QUANTITY:
		return "QUANTITY"
	case BOOLEAN:
		return "BOOLEAN"
	case IDENTIFIER:
		return "IDENTIFIER"
	case PLUS:
		return "PLUS"
	case MINUS:
		return "MINUS"
	case MULTIPLY:
		return "MULTIPLY"
	case DIVIDE:
		return "DIVIDE"
	case MODULUS:
		return "MODULUS"
	case EXPONENT:
		return "EXPONENT"
	case ASSIGN:
		return "ASSIGN"
	case GREATER_THAN:
		return "GREATER_THAN"
	case LESS_THAN:
		return "LESS_THAN"
	case GREATER_EQUAL:
		return "GREATER_EQUAL"
	case LESS_EQUAL:
		return "LESS_EQUAL"
	case EQUAL:
		return "EQUAL"
	case NOT_EQUAL:
		return "NOT_EQUAL"
	case AND:
		return "AND"
	case OR:
		return "OR"
	case NOT:
		return "NOT"
	case LPAREN:
		return "LPAREN"
	case RPAREN:
		return "RPAREN"
	case COMMA:
		return "COMMA"
	case DOT:
		return "DOT"
	case AT_SIGN:
		return "AT_SIGN"
	case IF:
		return "IF"
	case THEN:
		return "THEN"
	case ELSE:
		return "ELSE"
	case ELIF:
		return "ELIF"
	case END:
		return "END"
	case FOR:
		return "FOR"
	case AS:
		return "AS"
	case AT:
		return "AT"
	case FROM:
		return "FROM"
	case IN:
		return "IN"
	case NAPKIN:
		return "NAPKIN"
	case TILDE:
		return "TILDE"
	case PRECISE:
		return "PRECISE"
	case OF:
		return "OF"
	case PER:
		return "PER"
	case OVER:
		return "OVER"
	case WITH:
		return "WITH"
	case DOWNTIME:
		return "DOWNTIME"
	case WHILE:
		return "WHILE"
	case RETURN:
		return "RETURN"
	case BREAK:
		return "BREAK"
	case CONTINUE:
		return "CONTINUE"
	case LET:
		return "LET"
	case CONST:
		return "CONST"
	case FUNC_AVG:
		return "FUNC_AVG"
	case FUNC_SQRT:
		return "FUNC_SQRT"
	case FUNC_SUM:
		return "FUNC_SUM"
	case FUNC_AVERAGE_OF:
		return "FUNC_AVERAGE_OF"
	case FUNC_SQUARE_ROOT_OF:
		return "FUNC_SQUARE_ROOT_OF"
	case FUNC_SUM_OF:
		return "FUNC_SUM_OF"
	case DATE_TODAY:
		return "DATE_TODAY"
	case DATE_TOMORROW:
		return "DATE_TOMORROW"
	case DATE_YESTERDAY:
		return "DATE_YESTERDAY"
	case DATE_THIS_WEEK:
		return "DATE_THIS_WEEK"
	case DATE_THIS_MONTH:
		return "DATE_THIS_MONTH"
	case DATE_THIS_YEAR:
		return "DATE_THIS_YEAR"
	case DATE_NEXT_WEEK:
		return "DATE_NEXT_WEEK"
	case DATE_NEXT_MONTH:
		return "DATE_NEXT_MONTH"
	case DATE_NEXT_YEAR:
		return "DATE_NEXT_YEAR"
	case DATE_LAST_WEEK:
		return "DATE_LAST_WEEK"
	case DATE_LAST_MONTH:
		return "DATE_LAST_MONTH"
	case DATE_LAST_YEAR:
		return "DATE_LAST_YEAR"
	case DATE_WEEKDAY:
		return "DATE_WEEKDAY"
	case DATE_THIS_WEEKDAY:
		return "DATE_THIS_WEEKDAY"
	case DATE_NEXT_WEEKDAY:
		return "DATE_NEXT_WEEKDAY"
	case DATE_LAST_WEEKDAY:
		return "DATE_LAST_WEEKDAY"
	case DATE_THIS_MONTH_NAME:
		return "DATE_THIS_MONTH_NAME"
	case DATE_NEXT_MONTH_NAME:
		return "DATE_NEXT_MONTH_NAME"
	case DATE_LAST_MONTH_NAME:
		return "DATE_LAST_MONTH_NAME"
	case CALENDAR_QUARTER_LITERAL:
		return "CALENDAR_QUARTER_LITERAL"
	case FISCAL_QUARTER_LITERAL:
		return "FISCAL_QUARTER_LITERAL"
	case FISCAL_YEAR_LITERAL:
		return "FISCAL_YEAR_LITERAL"
	case CALENDAR_YEAR_LITERAL:
		return "CALENDAR_YEAR_LITERAL"
	case AGO:
		return "AGO"
	case START_OF:
		return "START_OF"
	case END_OF:
		return "END_OF"
	case BETWEEN:
		return "BETWEEN"
	case LENGTH_OF:
		return "LENGTH_OF"
	case DAYS_IN:
		return "DAYS_IN"
	case DATE_THIS_QUARTER:
		return "DATE_THIS_QUARTER"
	case DATE_NEXT_QUARTER:
		return "DATE_NEXT_QUARTER"
	case DATE_LAST_QUARTER:
		return "DATE_LAST_QUARTER"
	case DATE_THIS_FISCAL_QUARTER:
		return "DATE_THIS_FISCAL_QUARTER"
	case DATE_NEXT_FISCAL_QUARTER:
		return "DATE_NEXT_FISCAL_QUARTER"
	case DATE_LAST_FISCAL_QUARTER:
		return "DATE_LAST_FISCAL_QUARTER"
	case DATE_THIS_FISCAL_YEAR:
		return "DATE_THIS_FISCAL_YEAR"
	case DATE_NEXT_FISCAL_YEAR:
		return "DATE_NEXT_FISCAL_YEAR"
	case DATE_LAST_FISCAL_YEAR:
		return "DATE_LAST_FISCAL_YEAR"
	case DATE_LITERAL:
		return "DATE_LITERAL"
	case DURATION_LITERAL:
		return "DURATION_LITERAL"
	case NEWLINE:
		return "NEWLINE"
	case EOF:
		return "EOF"
	case ERROR:
		return "ERROR"
	default:
		return fmt.Sprintf("UNKNOWN(%d)", tt)
	}
}

// Token represents a lexical token
type Token struct {
	Type         TokenType
	Value        string // Normalized value (e.g., "1000" with separators stripped)
	OriginalText string // Original text from source (e.g., "1,000")
	Line         int
	Column       int
	StartPos     int // Byte offset in source where token starts
	EndPos       int // Byte offset in source where token ends
}

// reservedKeywordTokens is the set of token types that correspond to reserved keywords.
// Built at init time from ReservedKeywords for O(1) lookup.
var reservedKeywordTokens map[TokenType]bool

func init() {
	reservedKeywordTokens = make(map[TokenType]bool, len(ReservedKeywords)+len(DateKeywords))
	for _, tt := range ReservedKeywords {
		reservedKeywordTokens[tt] = true
	}
	// Date keywords (today, tomorrow, yesterday) are also reserved —
	// they cannot be used as variable names.
	for _, tt := range DateKeywords {
		reservedKeywordTokens[tt] = true
	}
}

// IsReservedKeywordToken reports whether the given token type corresponds
// to a reserved keyword (e.g., END, IF, FOR). This is useful for diagnostics
// that need to detect when a user attempts to use a reserved keyword as a
// variable name.
func IsReservedKeywordToken(t TokenType) bool {
	return reservedKeywordTokens[t]
}

// String returns a string representation of the token
func (t Token) String() string {
	return fmt.Sprintf("Token(%s, %q, %d:%d)", t.Type, t.Value, t.Line, t.Column)
}
