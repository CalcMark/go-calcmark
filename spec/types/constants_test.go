package types

import "testing"

func TestAvogadroConstantIsExactPerMole(t *testing.T) {
	a := AvogadroConstant()
	if a.PerUnit != "mol" {
		t.Errorf("PerUnit = %q, want mol", a.PerUnit)
	}
	if a.Amount.Unit != "" {
		t.Errorf("Amount.Unit = %q, want no unit (a count)", a.Amount.Unit)
	}
	if got := a.Amount.Value.String(); got != "602214076000000000000000" {
		t.Errorf("value = %s, want 602214076000000000000000", got)
	}
}
