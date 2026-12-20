package types

import "github.com/shopspring/decimal"

// avogadroNumber is the number of particles in one mole. It is exact: the
// 2019 SI redefinition fixed it (https://www.bipm.org/en/si-base-units/mole).
var avogadroNumber = decimal.RequireFromString("602214076000000000000000")

// AvogadroConstant returns the Avogadro constant as a count per mole, so
// moles times AVOGADRO is a plain particle count.
func AvogadroConstant() *Rate {
	return NewRate(&Quantity{Value: avogadroNumber, Unit: ""}, "mol")
}
