package interpreter

import (
	"fmt"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
	"github.com/CalcMark/go-calcmark/v2/spec/units"
	"github.com/shopspring/decimal"
)

// evalUnitConversion evaluates explicit unit conversion: "10 meters in feet"
// Also handles rate-to-rate conversion: "10 m/s in inch/s"
// Also handles currency conversion: "100 USD in EUR" (requires exchange rate in frontmatter)
func (interp *Interpreter) evalUnitConversion(u *ast.UnitConversion) (types.Type, error) {
	// Resolve the target unit using measurement conventions.
	// This is a pre-interpreter step for the target side of "X in Y".
	targetUnit := interp.resolveUnit(u.TargetUnit)

	// Evaluate the quantity expression
	result, err := interp.evalForConversion(u.Quantity, targetUnit)
	if err != nil {
		return nil, err
	}

	// Check if this is currency conversion (currency codes are not affected by measurement conventions)
	if currency, ok := result.(*types.Currency); ok {
		return interp.evalCurrencyConversion(currency, targetUnit)
	}

	// Check if this is a rate-to-rate conversion
	if u.TargetTimeUnit != "" {
		// Bridge: Speed quantity -> Rate (e.g., "60 kph in m/s")
		if qty, ok := result.(*types.Quantity); ok && units.IsSpeedUnit(qty.Unit) {
			coerced, err := interp.coerceSpeedToRate(qty)
			if err != nil {
				return nil, err
			}
			return interp.evalRateUnitConversion(coerced, targetUnit, u.TargetTimeUnit)
		}
		return interp.evalRateUnitConversion(result, targetUnit, u.TargetTimeUnit)
	}

	// Check if source is a rate and target is a time unit
	// This handles "10 MB/day in seconds" -> keep MB, convert day to seconds
	if rate, ok := result.(*types.Rate); ok {
		if types.IsTimeUnit(targetUnit) {
			return interp.evalRateUnitConversion(result, rate.Amount.Unit, targetUnit)
		}
		// Bridge: Rate -> Speed quantity (e.g., "60 km/h in mph")
		if units.IsSpeedUnit(targetUnit) {
			return interp.coerceRateToSpeed(rate, targetUnit)
		}
		return nil, fmt.Errorf("rate conversion requires a rate target (e.g., 'MB/s'), got '%s'; use '%s in %s/%s' or '%s per %s'",
			targetUnit, rate.String(), rate.Amount.Unit, targetUnit, rate.String(), targetUnit)
	}

	// Duration conversion: "1 day in seconds", "2 weeks in hours"
	if duration, ok := result.(*types.Duration); ok {
		converted, err := duration.Convert(durationTarget(targetUnit))
		if err != nil {
			return nil, fmt.Errorf("cannot convert duration: %w", err)
		}
		return converted, nil
	}

	if p, ok := result.(*types.Period); ok {
		// Period basis conversion (v2.0): `Q1 as fiscal`, `this fiscal
		// year as calendar`, etc. Returns a *types.Period of the target
		// basis whose dates contain the input period's midpoint.
		if isPeriodBasisTarget(targetUnit) {
			return interp.convertPeriodBasis(p, targetUnit)
		}
		// Period-to-duration conversion: "Q1 in days", "this month
		// in weeks". v2.0: period expressions evaluate to
		// *types.Period directly; the duration is End − Start + 1
		// day (closed-interval, day-precision).
		days := int(p.End.Time.Sub(p.Start.Time).Hours()/24) + 1
		dur := &types.Duration{Value: decimal.NewFromInt(int64(days)), Unit: "day"}
		converted, err := dur.Convert(durationTarget(targetUnit))
		if err != nil {
			return nil, fmt.Errorf("cannot convert period duration: %w", err)
		}
		return converted, nil
	}

	// Fraction with unit: convert to Duration or Quantity before proceeding.
	// This handles "1/2 hour in minutes" and "1/4 cup in ml".
	if frac, ok := result.(*types.Fraction); ok && frac.Unit != "" {
		dec := fractionToNumber(frac)
		if types.IsValidDurationUnit(frac.Unit) {
			dur := &types.Duration{Value: dec.Value, Unit: frac.Unit}
			converted, err := dur.Convert(durationTarget(targetUnit))
			if err != nil {
				return nil, fmt.Errorf("cannot convert duration: %w", err)
			}
			return converted, nil
		}
		// Treat as quantity
		result = &types.Quantity{Value: dec.Value, Unit: frac.Unit}
	}

	// Standard quantity conversion
	qty, ok := result.(*types.Quantity)
	if !ok {
		// Date inputs need a period to be convertible to a duration.
		// The pre-v2 error message named "period" explicitly so users
		// know how to fix it; preserve that wording.
		if _, isDate := result.(*types.Date); isDate {
			return nil, fmt.Errorf("'in' conversion requires a period (got Date — use a period like 'this month', 'Q1', or 'FQ1')")
		}
		if n, isNumber := result.(*types.Number); isNumber {
			return nil, plainNumberConversionError(u.Quantity, n, u.TargetUnit)
		}
		return nil, fmt.Errorf("'in' conversion requires a quantity or duration, got %s", describeValue(result))
	}

	// Use existing unit conversion logic
	converted, err := convertQuantity(qty, targetUnit)
	if err != nil {
		return nil, err
	}

	// Clone to avoid mutating the stored variable value, then mark as
	// explicit so convert_to transforms and auto-scaling skip this result.
	out := &types.Quantity{
		Value: converted.Value,
		Unit:  converted.Unit,
	}
	out.IsExplicit = true
	return out, nil
}

// evalForConversion evaluates the value a conversion applies to. Amounts in
// different currencies can't be added, but once the target is known each can
// be converted to it first: "$100 + €50 in USD" adds $100 and $55. Every
// other value evaluates as usual.
func (interp *Interpreter) evalForConversion(node ast.Node, target string) (types.Type, error) {
	sum, ok := node.(*ast.BinaryOp)
	if !ok || (sum.Operator != "+" && sum.Operator != "-") {
		return interp.evalNode(node)
	}
	if off, ok := sum.Right.(*ast.PercentOff); ok && off.Base == nil {
		return interp.evalNode(node) // "price - 10% off" is a discount, not a sum
	}

	left, err := interp.evalForConversion(sum.Left, target)
	if err != nil {
		return nil, err
	}
	right, err := interp.evalForConversion(sum.Right, target)
	if err != nil {
		return nil, err
	}
	leftMoney, leftOK := left.(*types.Currency)
	rightMoney, rightOK := right.(*types.Currency)
	if leftOK && rightOK && !leftMoney.IsSameCurrency(rightMoney) {
		if left, err = interp.evalCurrencyConversion(leftMoney, target); err != nil {
			return nil, err
		}
		if right, err = interp.evalCurrencyConversion(rightMoney, target); err != nil {
			return nil, err
		}
	}
	return interp.applyBinaryOp(sum, left, right)
}

// evalCurrencyConversion converts a currency value to another currency.
// Requires an exchange rate, in either direction, in the frontmatter.
// Example: "100 USD in EUR" with exchange rate USD_EUR: 0.92 → €92.00
func (interp *Interpreter) evalCurrencyConversion(currency *types.Currency, targetCode string) (types.Type, error) {
	_, isQuantityUnit := units.NormalizeUnitName(targetCode)
	if isQuantityUnit || types.IsValidDurationUnit(targetCode) {
		return nil, fmt.Errorf("cannot convert currency (%s) to unit '%s'; use a currency code like USD, EUR, GBP",
			currency.Code, targetCode)
	}

	// Normalize the target currency code
	normalizedTarget := types.NormalizeCurrencyCode(targetCode)

	// Validate target looks like a currency code (3 uppercase letters)
	if !looksLikeCurrencyCode(normalizedTarget) {
		return nil, fmt.Errorf("'%s' is not a valid currency code; use ISO 4217 codes like USD, EUR, GBP", targetCode)
	}

	// Same currency - no conversion needed
	if currency.Code == normalizedTarget {
		return currency, nil
	}

	convertedValue, found := interp.env.ConvertCurrency(currency.Value, currency.Code, normalizedTarget)
	if !found {
		return nil, &MissingRateError{From: currency.Code, To: normalizedTarget}
	}

	// Get the display symbol for the target currency
	targetSymbol := types.GetCurrencySymbol(normalizedTarget)

	return types.NewCurrency(convertedValue, targetSymbol), nil
}

// evalRateUnitConversion handles rate-to-rate conversion: "10 m/s in inch/s"
// Rules:
//   - Source must be a Rate
//   - Quantity units must be convertible (e.g., length-to-length)
//   - Time units must both be valid time units
func (interp *Interpreter) evalRateUnitConversion(result types.Type, targetUnit, targetTimeUnit string) (types.Type, error) {
	rate, ok := result.(*types.Rate)
	if !ok {
		return nil, fmt.Errorf("rate unit conversion (e.g., 'm/s in inch/s') requires a rate, got %s", describeValue(result))
	}

	// Convert the quantity part (e.g., meters to inches)
	convertedAmount, err := convertQuantity(rate.Amount, targetUnit)
	if err != nil {
		return nil, fmt.Errorf("cannot convert rate quantity: %w", err)
	}

	targetPer := types.NewRate(convertedAmount, targetTimeUnit).PerUnit
	scaled, err := scaleRateDenominator(convertedAmount.Value, rate.PerUnit, targetPer)
	if err != nil {
		return nil, err
	}
	return types.NewRate(&types.Quantity{Value: scaled, Unit: convertedAmount.Unit}, targetPer), nil
}

// scaleRateDenominator re-expresses an amount per sourcePer as an amount
// per targetPer: 2 per L is 0.002 per mL, 60 per hour is 1 per minute.
// Both denominators must measure the same thing.
func scaleRateDenominator(amount decimal.Decimal, sourcePer, targetPer string) (decimal.Decimal, error) {
	if sourcePer == targetPer {
		return amount, nil
	}
	if types.IsTimeUnit(sourcePer) && types.IsTimeUnit(targetPer) {
		sourceSeconds, err := types.TimeUnitToSeconds(sourcePer)
		if err != nil {
			return decimal.Zero, fmt.Errorf("invalid source time unit '%s': %w", sourcePer, err)
		}
		targetSeconds, err := types.TimeUnitToSeconds(targetPer)
		if err != nil {
			return decimal.Zero, fmt.Errorf("invalid target time unit '%s': %w", targetPer, err)
		}
		// From /s to /min multiplies by 60; from /min to /s divides by 60.
		return amount.Mul(targetSeconds.Div(sourceSeconds)), nil
	}
	// How many source units fit in one target unit: 1 mL = 0.001 L.
	sourcePerTarget, err := convertWithinCategory(decimal.NewFromInt(1), targetPer, sourcePer)
	if err != nil {
		return decimal.Zero, fmt.Errorf("cannot convert a rate per %s to a rate per %s: they measure different things", sourcePer, targetPer)
	}
	return amount.Mul(sourcePerTarget), nil
}

// looksLikeCurrencyCode checks if a string looks like a currency code (3 uppercase ASCII letters).
func looksLikeCurrencyCode(s string) bool {
	if len(s) != 3 {
		return false
	}
	for _, r := range s {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

// durationTarget reads a conversion target as a time unit when the value
// being converted is a duration. The parser leaves "m" as written because
// it is also metres; here a duration makes it minutes.
func durationTarget(target string) string {
	if types.IsValidDurationUnit(target) {
		return target
	}
	if normalized := types.NormalizeTimeUnit(target); types.IsValidDurationUnit(normalized) {
		return normalized
	}
	return target
}
