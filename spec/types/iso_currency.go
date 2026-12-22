package types

import (
	"slices"

	"golang.org/x/text/currency"
)

// notMoney are ISO 4217 codes that are not currencies people hold: test
// codes, units of account and metals.
var notMoney = []string{"XXX", "XTS", "XUA", "XAG", "XAU"}

// IsISOCurrency reports whether code is a currency's ISO 4217 code, in
// capitals: "GBP" is, "gbp", "£" and "XXX" are not.
func IsISOCurrency(code string) bool {
	if len(code) != 3 || slices.Contains(notMoney, code) {
		return false
	}
	for _, r := range code {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	unit, err := currency.ParseISO(code)
	return err == nil && unit.String() == code
}
