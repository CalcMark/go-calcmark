package interpreter

import (
	"testing"

	"github.com/shopspring/decimal"
)

// A currency code counts as declared once any exchange rate names it,
// on either side.
func TestEnvironmentDeclaresCurrency(t *testing.T) {
	env := NewEnvironment()
	env.SetExchangeRate("CLP", "GBP", decimal.RequireFromString("0.00085"))
	for code, want := range map[string]bool{"CLP": true, "GBP": true, "clp": true, "USD": false, "API": false} {
		if got := env.DeclaresCurrency(code); got != want {
			t.Errorf("DeclaresCurrency(%q) = %v, want %v", code, got, want)
		}
	}
}
