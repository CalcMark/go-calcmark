package interpreter

import (
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
	"github.com/CalcMark/go-calcmark/v2/spec/units"
	"github.com/shopspring/decimal"
)

// Binary and unary operators.

func (interp *Interpreter) evalBinaryOp(b *ast.BinaryOp) (types.Type, error) {
	// "price * 10% off" and "price - 10% off" both mean the discounted price.
	if off, ok := b.Right.(*ast.PercentOff); ok && off.Base == nil {
		return interp.evalTrailingPercentOff(b.Operator, b.Left, off)
	}

	evalOperand := interp.evalNode
	if b.Operator == "^" {
		evalOperand = interp.evalUnlimited
	}
	left, err := evalOperand(b.Left)
	if err != nil {
		return nil, err
	}

	right, err := evalOperand(b.Right)
	if err != nil {
		return nil, err
	}
	return interp.applyBinaryOp(b, left, right)
}

// applyBinaryOp applies b's operator to its evaluated operands.
func (interp *Interpreter) applyBinaryOp(b *ast.BinaryOp, left, right types.Type) (types.Type, error) {
	// Cross-currency rate normalization. `evalBinaryOperation` is a
	// pure function with no access to the interpreter env, but
	// currency conversion needs the frontmatter exchange table — so
	// we rewrite the right operand here (where env is reachable)
	// before delegating. Only fires on `+`/`-` between two currency
	// rates with different ISO codes; everything else passes through
	// untouched. Failed conversions (no matching rate) fall through
	// to the existing refusal path so the user gets a clear error.
	if b.Operator == "+" || b.Operator == "-" {
		if converted, ok := interp.maybeConvertRateCurrency(left, right); ok {
			right = converted
		}
	}

	result, err := evalBinaryOperation(left, right, b.Operator)
	if err != nil {
		return nil, err
	}
	if (b.Spelled == "x" || b.Spelled == "X") && interp.env.Has(b.Spelled) {
		interp.addNote(Note{
			Code:    NoteLetterXMultiply,
			Message: fmt.Sprintf("%s is a variable, but between two values it means multiply here; write * to make that clear", b.Spelled),
		})
	}
	if note, ok := conversionNote(left, right, b.Operator); ok {
		interp.addNote(note)
	}
	return result, nil
}

// maybeConvertRateCurrency rewrites the right operand of a +/- when
// both sides are currency rates with different currencies, converting
// the right rate's amount into the left rate's currency using the
// env's exchange table. Returns (newRate, true) on success and
// (nil, false) when no conversion applies — either because the
// operands aren't both currency rates, the currencies already match,
// or no exchange rate is configured.
//
// The conversion preserves PerUnit (time-unit cancellation happens
// later in tryRateRateAddition). It only swaps the numerator amount
// and currency symbol so the subsequent dispatch sees same-currency
// rates and the cancellation predicate accepts them.
func (interp *Interpreter) maybeConvertRateCurrency(left, right types.Type) (types.Type, bool) {
	leftRate, ok := left.(*types.Rate)
	if !ok {
		return nil, false
	}
	rightRate, ok := right.(*types.Rate)
	if !ok {
		return nil, false
	}
	// Both numerators must be currency (symbol or ISO code).
	if !types.IsCurrencyCode(leftRate.Amount.Unit) || !types.IsCurrencyCode(rightRate.Amount.Unit) {
		return nil, false
	}
	leftCode := types.NormalizeCurrencyCode(leftRate.Amount.Unit)
	rightCode := types.NormalizeCurrencyCode(rightRate.Amount.Unit)
	if leftCode == rightCode {
		// Same currency — no conversion needed; the regular
		// cancellation engine handles it.
		return nil, false
	}
	convertedValue, found := interp.env.ConvertCurrency(rightRate.Amount.Value, rightCode, leftCode)
	if !found {
		// No rate configured — let the addition refuse downstream.
		return nil, false
	}
	return &types.Rate{
		Amount: &types.Quantity{
			Value: convertedValue,
			Unit:  leftRate.Amount.Unit, // preserve user-typed symbol
		},
		PerUnit: rightRate.PerUnit,
	}, true
}

func (interp *Interpreter) evalComparisonOp(c *ast.ComparisonOp) (types.Type, error) {
	left, err := interp.evalNode(c.Left)
	if err != nil {
		return nil, err
	}

	right, err := interp.evalNode(c.Right)
	if err != nil {
		return nil, err
	}

	return evalComparison(left, right, c.Operator)
}

func (interp *Interpreter) evalUnaryOp(u *ast.UnaryOp) (types.Type, error) {
	operand, err := interp.evalNode(u.Operand)
	if err != nil {
		return nil, err
	}

	return evalUnaryOperation(operand, u.Operator)
}

// evalBinaryOperation performs binary arithmetic operations.
// This is a pure function for easier testing.
func evalBinaryOperation(left, right types.Type, operator string) (types.Type, error) {
	// Array normalization (go-calcmark#118): element-wise with scalar
	// broadcasting. Sits above every scalar rule so those stay untouched.
	if _, ok := left.(*types.Array); ok {
		return evalArrayBinaryOp(left, right, operator)
	}
	if _, ok := right.(*types.Array); ok {
		return evalArrayBinaryOp(left, right, operator)
	}

	// Fraction normalization — handles Fraction×Fraction, Fraction×Number,
	// and Fraction as scalar multiplier for other types.

	// Fraction ^ anything: three cases
	if leftFrac, ok := left.(*types.Fraction); ok && operator == "^" {
		if rightNum, ok := right.(*types.Number); ok {
			exp, err := boundedExponent(rightNum.Value)
			if err != nil {
				return nil, err
			}
			// Case 1: exponent > maxExponent → convert to decimal (DoS protection)
			if magnitudeExceeds(exp, maxExponent) {
				return evalBinaryOperation(fractionToNumber(leftFrac), right, operator)
			}
			if exp.Equal(exp.Truncate(0)) {
				// Case 2: integer exponent → exact fraction result
				n := exp.IntPart()
				return fractionPow(leftFrac, n)
			}
			// Case 3: fractional exponent → convert to decimal
			return evalBinaryOperation(fractionToNumber(leftFrac), right, operator)
		}
		// Fraction ^ Fraction → convert both to decimal
		if rightFrac, ok := right.(*types.Fraction); ok {
			return evalBinaryOperation(fractionToNumber(leftFrac), fractionToNumber(rightFrac), operator)
		}
	}

	// Denominator pre-check: if product would be too large, convert to decimal
	if leftFrac, ok := left.(*types.Fraction); ok {
		if rightFrac, ok := right.(*types.Fraction); ok {
			if leftFrac.Denom().BitLen()+rightFrac.Denom().BitLen() > denominatorBitLenLimit {
				return evalBinaryOperation(fractionToNumber(leftFrac), fractionToNumber(rightFrac), operator)
			}
			return evalFractionOperation(leftFrac, rightFrac, operator)
		}
		if _, ok := right.(*types.Number); ok {
			rightFrac := numberToFraction(right.(*types.Number))
			return evalFractionOperation(leftFrac, rightFrac, operator)
		}
		// Fraction × non-numeric type (Currency, Duration, Rate, Quantity)
		// → convert fraction to decimal, fall through to existing dispatch
		left = fractionToNumber(leftFrac)
	}
	// Mirror for right-side fraction
	if rightFrac, ok := right.(*types.Fraction); ok {
		if _, ok := left.(*types.Number); ok {
			leftFrac := numberToFraction(left.(*types.Number))
			return evalFractionOperation(leftFrac, rightFrac, operator)
		}
		// Non-numeric × Fraction → convert fraction to decimal
		right = fractionToNumber(rightFrac)
	}

	// Speed-quantity left-side widening (U6, AE4). When the left
	// operand is a Speed-shaped Quantity (e.g., `60 mph`, `100 kph`)
	// and the right is a Duration, coerce the speed to its underlying
	// Rate (`60 mph` → `60 mi/hour`) and recurse through the
	// cancellation engine. The result is the distance:
	// `60 mph × 2 hours` → coerce → `60 mi/hour × 2 hours` → cancel
	// hour → `120 mi` (Quantity).
	//
	// Mirrors the rate-on-RIGHT commute below in shape but fires
	// only for `Quantity × Duration` where the Quantity is a known
	// Speed unit. Anything else falls through to standard dispatch.
	if operator == "*" {
		if leftQty, ok := left.(*types.Quantity); ok {
			if _, rightIsDur := right.(*types.Duration); rightIsDur {
				if coercedRate, isSpeed := coerceSpeedQuantityToRate(leftQty); isSpeed {
					return evalBinaryOperation(coercedRate, right, operator)
				}
			}
		}
	}

	// Rate on the RIGHT of `*`: multiplication commutes, so swap and let
	// the rate-on-the-LEFT rules below decide. "8 * $20/hour" scales to
	// "$160/hour" exactly like "$20/hour * 8", and "3 days * $20/hour"
	// cancels through the same engine as "$20/hour * 3 days". (Before
	// this, a rate on the right was silently stripped to its amount,
	// which turned "8 * rate * 3 days" into an un-cancellable
	// "160 $ × 3 days" error.)
	//
	// Rate on the RIGHT of `/` still widens: extract the rate's Amount
	// and drop the time denominator, so "100 / (10/second)" reads as
	// "100 divided by 10".
	//
	// The exception is an amount with units over a rate per unit of
	// time: "$420k / ($31k/month)" is how long the money lasts, and
	// "635 mi / 65 mph" is how long the drive takes.
	if operator == "/" {
		if result, applies, err := amountOverTimeRate(left, right); applies {
			return result, err
		}
		if result, applies, err := amountOverRatio(left, right); applies {
			return result, err
		}
	}
	if rightRate, ok := right.(*types.Rate); ok {
		if _, leftIsRate := left.(*types.Rate); !leftIsRate {
			switch operator {
			case "*":
				return evalBinaryOperation(rightRate, left, operator)
			case "/":
				return evalBinaryOperation(left, rightRate.Amount, operator)
			}
		}
	}

	// Percentage arithmetic widening: when a Percentage appears on the RIGHT
	// side of + or -, apply it proportionally to the left operand.
	// "salary + 32%" means "salary * 1.32" (increase by 32%).
	// "price - 20%" means "price * 0.80" (decrease by 20%).
	//
	// Percentage on the LEFT with a non-Percentage right operand is an error.
	// Percentage + Percentage does decimal addition (32% + 10% = 42%).
	if operator == "+" || operator == "-" {
		if rightPct, ok := right.(*types.Percentage); ok {
			if _, leftIsPct := left.(*types.Percentage); !leftIsPct {
				return evalPercentageWidening(left, rightPct, operator)
			}
		}
		if _, leftIsPct := left.(*types.Percentage); leftIsPct {
			if _, rightIsPct := right.(*types.Percentage); !rightIsPct {
				return nil, fmt.Errorf("cannot add percentage to %s; percentage must appear on the right (e.g., value %s %s)",
					describeValue(right), operator, left.(*types.Percentage).String())
			}
		}
	}

	// Percentage normalization for * and /: extract the decimal value.
	// "100 * 20%" = "100 * 0.2" = 20. No widening on multiplication.
	if operator == "*" || operator == "/" || operator == "%" || operator == "^" {
		if pct, ok := left.(*types.Percentage); ok {
			return evalBinaryOperation(types.NewNumber(pct.Value), right, operator)
		}
		if pct, ok := right.(*types.Percentage); ok {
			return evalBinaryOperation(left, types.NewNumber(pct.Value), operator)
		}
	}

	// Normalize unitless quantities to numbers before type dispatch.
	// Unitless quantities arise from accumulate/over on unitless rates,
	// or from rate widening on unitless rates (e.g., 100/second → Amount{100, ""}).
	if q, ok := left.(*types.Quantity); ok && q.Unit == "" {
		return evalBinaryOperation(types.NewNumber(q.Value), right, operator)
	}
	if q, ok := right.(*types.Quantity); ok && q.Unit == "" {
		return evalBinaryOperation(left, types.NewNumber(q.Value), operator)
	}

	// Boolean operations (AND, OR)
	if leftBool, ok := left.(*types.Boolean); ok {
		if rightBool, ok := right.(*types.Boolean); ok {
			switch operator {
			case "and":
				return types.NewBoolean(leftBool.Value && rightBool.Value), nil
			case "or":
				return types.NewBoolean(leftBool.Value || rightBool.Value), nil
			}
		}
		// AND/OR with non-boolean right operand
		if operator == "and" || operator == "or" {
			return nil, fmt.Errorf("'%s' needs true/false on both sides, got %s and %s", operator, describeValue(left), describeValue(right))
		}
	}

	// Number operations
	if leftNum, ok := left.(*types.Number); ok {
		if rightNum, ok := right.(*types.Number); ok {
			return evalNumberOperation(leftNum, rightNum, operator)
		}
		// Number op Currency → Currency (e.g., "2 + $10" = "$12", "2 * $10" = "$20")
		if rightCur, ok := right.(*types.Currency); ok {
			switch operator {
			case "+":
				return types.NewCurrency(leftNum.Value.Add(rightCur.Value), rightCur.Symbol), nil
			case "-":
				return types.NewCurrency(leftNum.Value.Sub(rightCur.Value), rightCur.Symbol), nil
			case "*":
				return types.NewCurrency(leftNum.Value.Mul(rightCur.Value), rightCur.Symbol), nil
			}
		}
		// Number * Duration → Duration
		if rightDur, ok := right.(*types.Duration); ok && operator == "*" {
			result := leftNum.Value.Mul(rightDur.Value)
			return &types.Duration{Value: result, Unit: rightDur.Unit}, nil
		}
		// Note: Number * Rate is commuted above to Rate * Number (scaling).
	}

	// Number * Quantity → Quantity (e.g., "2 * 10 dogs" already handled above)
	// Quantity * Currency → Currency (coerce quantity to number, then multiply)
	if leftQty, ok := left.(*types.Quantity); ok {
		if rightCur, ok := right.(*types.Currency); ok && operator == "*" {
			return types.NewCurrency(leftQty.Value.Mul(rightCur.Value), rightCur.Symbol), nil
		}
	}

	// Currency operations
	if leftCur, ok := left.(*types.Currency); ok {
		// Currency * Quantity → Currency (coerce quantity to number, then multiply)
		if rightQty, ok := right.(*types.Quantity); ok && operator == "*" {
			return types.NewCurrency(leftCur.Value.Mul(rightQty.Value), leftCur.Symbol), nil
		}
		// Currency op Number → Currency (e.g., "10 EUR + 2" = "12 EUR")
		if rightNum, ok := right.(*types.Number); ok {
			switch operator {
			case "+":
				return types.NewCurrency(leftCur.Value.Add(rightNum.Value), leftCur.Symbol), nil
			case "-":
				return types.NewCurrency(leftCur.Value.Sub(rightNum.Value), leftCur.Symbol), nil
			case "*":
				return types.NewCurrency(leftCur.Value.Mul(rightNum.Value), leftCur.Symbol), nil
			case "/":
				if rightNum.Value.IsZero() {
					return nil, fmt.Errorf("division by zero")
				}
				return types.NewCurrency(leftCur.Value.Div(rightNum.Value), leftCur.Symbol), nil
			}
		}
		// Currency / standard Quantity → price per unit: "$12 / 3 kg" = "$4/kg".
		if rightQty, ok := right.(*types.Quantity); ok && operator == "/" && isStandardUnit(rightQty.Unit) {
			return quantityPerQuantity(&types.Quantity{Value: leftCur.Value, Unit: leftCur.Symbol}, rightQty)
		}
		// Currency / Duration → Rate (divide value by duration magnitude)
		// e.g., "$1000 / 4 days" = "$250/day"
		if rightDur, ok := right.(*types.Duration); ok && operator == "/" {
			if rightDur.Value.IsZero() {
				return nil, fmt.Errorf("division by zero")
			}
			return &types.Rate{
				Amount: &types.Quantity{
					Value: leftCur.Value.Div(rightDur.Value),
					Unit:  leftCur.Symbol,
				},
				PerUnit: types.NormalizeTimeUnit(rightDur.Unit),
			}, nil
		}
		// Currency op Currency (same type)
		if rightCur, ok := right.(*types.Currency); ok {
			if !leftCur.IsSameCurrency(rightCur) { // #95: compare by Code so $ and USD match
				return nil, fmt.Errorf("cannot %s different currencies: %s and %s",
					operator, leftCur.Code, rightCur.Code)
			}
			// Same-type * and / are nonsensical (square dollars, unitless ratio).
			// Users should use number() to extract the raw value first.
			switch operator {
			case "*":
				return nil, fmt.Errorf("cannot multiply currency by currency — the result would be \"square dollars\" which isn't a real unit. Use number() to get the raw values: number(%s) * number(%s)",
					leftCur.String(), rightCur.String())
			case "/":
				// Money over money in one currency is a plain ratio.
				return evalNumberOperation(
					&types.Number{Value: leftCur.Value},
					&types.Number{Value: rightCur.Value},
					"/",
				)
			}
			result, err := evalNumberOperation(
				&types.Number{Value: leftCur.Value},
				&types.Number{Value: rightCur.Value},
				operator,
			)
			if err != nil {
				return nil, err
			}
			return types.NewCurrency(result.(*types.Number).Value, leftCur.Symbol), nil
		}
	}

	// Period arithmetic (v2.0): asymmetric — `+` extends from the
	// period's END, `-` extends from its START. So `Q1 + 30 days` =
	// Mar 31 + 30 days; `Q1 - 5 days` = Jan 1 - 5 days. Period ==
	// Period is structural (start.Equal && end.Equal). Period ==
	// Date is a type error and falls through to the generic
	// type-mismatch error below.
	if leftPeriod, ok := left.(*types.Period); ok {
		if rightDur, ok := right.(*types.Duration); ok {
			switch operator {
			case "+":
				// End + Duration → Date past the period's end.
				return evalDateDurationOperation(leftPeriod.End, rightDur, "+")
			case "-":
				// Start - Duration → Date before the period's start.
				return evalDateDurationOperation(leftPeriod.Start, rightDur, "-")
			}
		}
		if rightPeriod, ok := right.(*types.Period); ok {
			switch operator {
			case "==":
				eq := leftPeriod.Start.Time.Equal(rightPeriod.Start.Time) &&
					leftPeriod.End.Time.Equal(rightPeriod.End.Time)
				return &types.Boolean{Value: eq}, nil
			case "!=":
				eq := leftPeriod.Start.Time.Equal(rightPeriod.Start.Time) &&
					leftPeriod.End.Time.Equal(rightPeriod.End.Time)
				return &types.Boolean{Value: !eq}, nil
			case "+", "-":
				return nil, fmt.Errorf("cannot %s two periods; use 'length of' to get a duration", operator)
			}
		}
	}

	// Date operations. Periods masquerading as dates (e.g., when a
	// Period flows through addition with a Duration on the right and
	// the Period was the LHS — already handled above; this Date arm
	// catches the case where a Period appears on the RHS of a Date
	// operation, which is unusual but not impossible).
	if leftDate, ok := left.(*types.Date); ok {
		if rightDur, ok := right.(*types.Duration); ok {
			return evalDateDurationOperation(leftDate, rightDur, operator)
		}
		if rightDate, ok := right.(*types.Date); ok {
			return evalDateDateOperation(leftDate, rightDate, operator)
		}
		// Date - Period: treat Period as its Start (legacy unwrap).
		if rightPeriod, ok := right.(*types.Period); ok && operator == "-" {
			return evalDateDateOperation(leftDate, rightPeriod.Start, "-")
		}
	}

	// Duration operations
	if leftDur, ok := left.(*types.Duration); ok {
		if rightDur, ok := right.(*types.Duration); ok {
			return evalDurationOperation(leftDur, rightDur, operator)
		}
		if rightNum, ok := right.(*types.Number); ok {
			return evalDurationNumberOperation(leftDur, rightNum, operator)
		}
	}

	// Rate operations (rate on the left — preserves rate type)
	if leftRate, ok := left.(*types.Rate); ok {
		// Rate * Number → Rate (scale the rate)
		// Rate / Number → Rate (divide the rate)
		if rightNum, ok := right.(*types.Number); ok {
			switch operator {
			case "*":
				return &types.Rate{
					Amount:  &types.Quantity{Value: leftRate.Amount.Value.Mul(rightNum.Value), Unit: leftRate.Amount.Unit},
					PerUnit: leftRate.PerUnit,
				}, nil
			case "/":
				if rightNum.Value.IsZero() {
					return nil, fmt.Errorf("division by zero")
				}
				return &types.Rate{
					Amount:  &types.Quantity{Value: leftRate.Amount.Value.Div(rightNum.Value), Unit: leftRate.Amount.Unit},
					PerUnit: leftRate.PerUnit,
				}, nil
			}
		}
		// Rate / Rate → Number (if same per-units, dimensionless ratio)
		if rightRate, ok := right.(*types.Rate); ok {
			if operator == "/" && leftRate.PerUnit == rightRate.PerUnit {
				if rightRate.Amount.Value.IsZero() {
					return nil, fmt.Errorf("division by zero")
				}
				result := leftRate.Amount.Value.Div(rightRate.Amount.Value)
				return types.NewNumber(result), nil
			}
		}
		// Rate +/- Rate → Rate (when both are time-based and the
		// numerator units cancel). The right rate is converted to the
		// left's PerUnit and numerator unit before the values combine
		// (first-unit-wins). Unlocks the natural addition syntax for
		// budgets and other mixed-period rates: `$1K/year + $70/week +
		// $0.5/day`. Cross-category numerators (e.g. $/h + MB/h) or
		// non-time PerUnits fall through to the generic refusal below.
		if rightRate, ok := right.(*types.Rate); ok && (operator == "+" || operator == "-") {
			if result, combined, _ := tryRateRateAddition(leftRate, rightRate, operator); combined {
				return result, nil
			}
		}
		// Rate * Duration → Currency / Quantity / Number, with the
		// duration converted to the rate's PerUnit before multiplying.
		// `$100/hour * 3 weeks` runs as: 3 weeks → 504 hours, then
		// 504 × $100 = $50,400. Result type tracks the rate's
		// numerator: currency-numerator → Currency, quantity-numerator
		// → Quantity (e.g. `40 hours/week * 3 weeks` → `120 hours`),
		// unitless-numerator → Number.
		if rightDur, ok := right.(*types.Duration); ok && operator == "*" {
			if result, cancelled, _ := rateTimesDuration(leftRate, rightDur); cancelled {
				return result, nil
			}
			// No cancellation — fall through to R6 refusal below.
			// (U4 wires the message at the rate-on-left fall-through.)
		}

		// Rate * Rate → Rate (with one time unit cancelled), or fully
		// reduced when the result has no remaining denominator. Used by
		// chained expressions like `$100/hour * 40 hours/week`:
		//   left.PerUnit=hour cancels right.Amount.Unit=hour
		//   → Rate{Amount: $4000, PerUnit: week}
		// We only attempt cancellation against the immediately
		// adjacent factor (left.PerUnit ↔ right.Amount.Unit). The
		// commuted case (right.PerUnit ↔ left.Amount.Unit) is handled
		// symmetrically. Anything else falls through to the existing
		// per-unit-equality `Rate / Rate → Number` rule above and the
		// generic error otherwise.
		if rightRate, ok := right.(*types.Rate); ok && operator == "*" {
			if result, ok, err := tryRateRateCancellation(leftRate, rightRate); err != nil {
				return nil, err
			} else if ok {
				return result, nil
			}
		}

		// Rate × Quantity — same-category cancellation (U2). Replaces
		// the long-standing too-permissive rule that silently dropped
		// the rate's PerUnit (`100/second × 10 KB → 1000 KB`). Now:
		// only cancels when units share a category (or are the same
		// Custom string). No cancellation → falls through to U4's
		// R6 refusal below.
		if rightQty, ok := right.(*types.Quantity); ok && operator == "*" {
			if result, cancelled, _ := rateTimesQuantity(leftRate, rightQty); cancelled {
				return result, nil
			}
			// No cancellation — fall through to R6 refusal at the end
			// of the leftRate block (a few lines below).
		}

		// U4 — R6 refusal contract for dimensional mismatch on
		// multiplication. When none of the Rate × X branches above
		// matched (or a cancellation was attempted and refused), the
		// operation has no sensible interpretation. Emit a friendly
		// "those don't compose" message that names both operands and
		// explains why, replacing the generic fallback at the bottom
		// of evalBinaryOperation. Division and other operators on Rate
		// still fall through to the generic error path.
		if operator == "*" {
			return nil, rateMismatchError(leftRate, right)
		}
	}

	// Quantity operations (with unit conversion - USER REQUIREMENT: first-unit-wins)
	if leftQty, ok := left.(*types.Quantity); ok {
		if rightQty, ok := right.(*types.Quantity); ok {
			return evalQuantityOperation(leftQty, rightQty, operator)
		}
		// Note: Quantity * Rate is commuted to Rate * Quantity above.
		// Quantity op Number (e.g., "10 dogs * 2" = "20 dogs", "5 dogs + 3" = "8 dogs")
		if rightNum, ok := right.(*types.Number); ok {
			switch operator {
			case "*":
				return &types.Quantity{Value: leftQty.Value.Mul(rightNum.Value), Unit: leftQty.Unit}, nil
			case "/":
				if rightNum.Value.IsZero() {
					return nil, fmt.Errorf("division by zero")
				}
				return &types.Quantity{Value: leftQty.Value.Div(rightNum.Value), Unit: leftQty.Unit}, nil
			case "+":
				return &types.Quantity{Value: leftQty.Value.Add(rightNum.Value), Unit: leftQty.Unit}, nil
			case "-":
				return &types.Quantity{Value: leftQty.Value.Sub(rightNum.Value), Unit: leftQty.Unit}, nil
			}
		}
	}

	// Number op Quantity (e.g., "2 * 10 dogs" = "20 dogs", "1 + 1 dogs" = "2 dogs")
	if leftNum, ok := left.(*types.Number); ok {
		if rightQty, ok := right.(*types.Quantity); ok {
			switch operator {
			case "*":
				return &types.Quantity{Value: leftNum.Value.Mul(rightQty.Value), Unit: rightQty.Unit}, nil
			case "+":
				return &types.Quantity{Value: leftNum.Value.Add(rightQty.Value), Unit: rightQty.Unit}, nil
			case "-":
				// Number - Quantity (keeps the quantity unit)
				return &types.Quantity{Value: leftNum.Value.Sub(rightQty.Value), Unit: rightQty.Unit}, nil
			}
		}
	}

	// Percentage + Percentage → Percentage (decimal add/sub)
	if leftPct, ok := left.(*types.Percentage); ok {
		if rightPct, ok := right.(*types.Percentage); ok {
			switch operator {
			case "+":
				return types.NewPercentage(leftPct.Value.Add(rightPct.Value)), nil
			case "-":
				return types.NewPercentage(leftPct.Value.Sub(rightPct.Value)), nil
			}
		}
	}

	// Bridge: Speed quantity * Duration → distance (e.g., "60 mph * 2 hours")
	// Only fires for Speed-category quantities, not all quantities.
	if operator == "*" {
		if leftQty, ok := left.(*types.Quantity); ok && units.IsSpeedUnit(leftQty.Unit) {
			if rightDur, ok := right.(*types.Duration); ok {
				return speedTimesDuration(leftQty, rightDur)
			}
		}
		if rightQty, ok := right.(*types.Quantity); ok && units.IsSpeedUnit(rightQty.Unit) {
			if leftDur, ok := left.(*types.Duration); ok {
				return speedTimesDuration(rightQty, leftDur)
			}
		}
	}

	// Provide helpful error messages for common mistakes
	return nil, unsupportedOperationError(left, right, operator)
}

// evalNumberOperation performs operations on two numbers.
func evalNumberOperation(left, right *types.Number, operator string) (types.Type, error) {
	var result decimal.Decimal

	switch operator {
	case "+":
		result = left.Value.Add(right.Value)
	case "-":
		result = left.Value.Sub(right.Value)
	case "*":
		result = left.Value.Mul(right.Value)
	case "/":
		if right.Value.IsZero() {
			return nil, fmt.Errorf("division by zero")
		}
		result = left.Value.Div(right.Value)
	case "%":
		if right.Value.IsZero() {
			return nil, fmt.Errorf("division by zero")
		}
		result = left.Value.Mod(right.Value)
	case "^":
		exp, err := boundedExponent(right.Value)
		if err != nil {
			return nil, err
		}
		if result, err = boundedPow(left.Value, exp); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unknown operator: %s", operator)
	}

	return types.NewNumber(result), nil
}

// evalPercentageWidening applies percentage widening to a left operand.
// value + pct → value * (1 + pct), value - pct → value * (1 - pct).
// The result preserves the left operand's type.
func evalPercentageWidening(left types.Type, pct *types.Percentage, operator string) (types.Type, error) {
	one := decOne
	var multiplier decimal.Decimal
	if operator == "+" {
		multiplier = one.Add(pct.Value)
	} else {
		multiplier = one.Sub(pct.Value)
	}

	switch v := left.(type) {
	case *types.Number:
		return types.NewNumber(v.Value.Mul(multiplier)), nil
	case *types.Currency:
		return types.NewCurrency(v.Value.Mul(multiplier), v.Symbol), nil
	case *types.Quantity:
		return &types.Quantity{
			Value:      v.Value.Mul(multiplier),
			Unit:       v.Unit,
			IsNapkin:   v.IsNapkin,
			IsExplicit: v.IsExplicit,
			IsPrecise:  v.IsPrecise,
		}, nil
	case *types.Duration:
		return &types.Duration{Value: v.Value.Mul(multiplier), Unit: v.Unit}, nil
	case *types.Rate:
		return &types.Rate{
			Amount:  &types.Quantity{Value: v.Amount.Value.Mul(multiplier), Unit: v.Amount.Unit},
			PerUnit: v.PerUnit,
		}, nil
	default:
		return nil, fmt.Errorf("cannot apply percentage to %s", describeValue(left))
	}
}

// evalDateDurationOperation handles date ± duration with unit-aware dispatch.
// Calendar units (year, month) use time.AddDate for correct month/year arithmetic.
// Day/week units use time.AddDate for exact day addition.
// Sub-day units (hour, minute, second, ms) use time.Add for nanosecond precision.
func evalDateDurationOperation(date *types.Date, dur *types.Duration, operator string) (types.Type, error) {
	sign := 1
	if operator == "-" {
		sign = -1
	} else if operator != "+" {
		return nil, fmt.Errorf("unsupported date-duration operation: %s", operator)
	}

	unit := strings.ToLower(dur.Unit)

	// Sub-day units are exact: add the precise number of nanoseconds.
	if secs, ok := subDayUnitSeconds(unit); ok {
		nanos := dur.Value.Mul(secs).Mul(decimal.NewFromInt(int64(time.Second))).Round(0).IntPart()
		return types.NewDateTime(date.Time.Add(time.Duration(int64(sign) * nanos))), nil
	}

	// Calendar and day units only make sense in whole amounts: a month has
	// no fixed length, and a date without a time has no half-days. Never
	// drop the fraction silently.
	if !dur.Value.IsInteger() {
		return nil, fractionalCalendarAmountError(dur, operator)
	}
	val := int(dur.Value.IntPart())

	switch unit {
	case "year", "years", "yr", "yrs":
		result := addMonthsClipped(date.Time, sign*val*12)
		if date.HasTime {
			return types.NewDateTime(result), nil
		}
		return types.NewDateFromTime(result), nil

	case "month", "months", "mo":
		result := addMonthsClipped(date.Time, sign*val)
		if date.HasTime {
			return types.NewDateTime(result), nil
		}
		return types.NewDateFromTime(result), nil

	case "quarter", "quarters":
		result := addMonthsClipped(date.Time, sign*val*3)
		if date.HasTime {
			return types.NewDateTime(result), nil
		}
		return types.NewDateFromTime(result), nil

	case "week", "weeks", "wk":
		result := date.Time.AddDate(0, 0, sign*val*7)
		if date.HasTime {
			return types.NewDateTime(result), nil
		}
		return types.NewDateFromTime(result), nil

	case "day", "days":
		result := date.Time.AddDate(0, 0, sign*val)
		if date.HasTime {
			return types.NewDateTime(result), nil
		}
		return types.NewDateFromTime(result), nil

	default:
		// Fallback: convert to days using legacy path for unknown units
		days := durationToDays(dur)
		switch operator {
		case "+":
			return types.NewDateFromTime(date.Time.AddDate(0, 0, days)), nil
		default:
			return types.NewDateFromTime(date.Time.AddDate(0, 0, -days)), nil
		}
	}
}

// subDayUnitSeconds returns the length in seconds of a sub-day time unit
// (hour, minute, second, millisecond and their spellings).
func subDayUnitSeconds(unit string) (decimal.Decimal, bool) {
	switch unit {
	case "hour", "hours", "hr", "hrs":
		return decimal.NewFromInt(3600), true
	case "minute", "minutes", "min", "mins":
		return decimal.NewFromInt(60), true
	case "second", "seconds", "sec", "secs":
		return decimal.NewFromInt(1), true
	case "millisecond", "milliseconds", "ms":
		return decimal.New(1, -3), true
	}
	return decimal.Zero, false
}

// fractionalCalendarAmountError explains why a fractional number of days,
// weeks, months, quarters or years cannot be added to a date, and what to
// write instead.
func fractionalCalendarAmountError(dur *types.Duration, operator string) error {
	verb := "add"
	if operator == "-" {
		verb = "subtract"
	}
	unit := types.NormalizeTimeUnit(dur.Unit)
	amount := dur.Value.String()
	switch unit {
	case "day":
		return fmt.Errorf("cannot %s %s days to a date: use a whole number of days, or add hours (for example + %s hours)",
			verb, amount, dur.Value.Mul(decimal.NewFromInt(24)).Round(2).String())
	case "week":
		return fmt.Errorf("cannot %s %s weeks to a date: use a whole number of weeks, or days (for example + %s days)",
			verb, amount, dur.Value.Mul(decimal.NewFromInt(7)).Round(0).String())
	default:
		return fmt.Errorf("cannot %s %s %ss to a date: %ss differ in length, so use a whole number of %ss and add the rest in days",
			verb, amount, unit, unit, unit)
	}
}

// evalDateDateOperation handles date - date → duration.
func evalDateDateOperation(left, right *types.Date, operator string) (types.Type, error) {
	if operator != "-" {
		return nil, fmt.Errorf("can only subtract dates, not %s", operator)
	}

	days := left.DaysBetween(right)
	return &types.Duration{
		Value: decimal.NewFromInt(int64(days)),
		Unit:  "days",
	}, nil
}

// evalDurationOperation handles duration ± duration.
func evalDurationOperation(left, right *types.Duration, operator string) (types.Type, error) {
	// Convert both to seconds for arithmetic
	leftSec := left.ToSeconds()
	rightSec := right.ToSeconds()

	var resultSec decimal.Decimal

	switch operator {
	case "+":
		resultSec = leftSec.Add(rightSec)
	case "-":
		resultSec = leftSec.Sub(rightSec)
	case "/":
		// A duration over a duration is a plain ratio: 1 week / 1 day = 7.
		return evalNumberOperation(&types.Number{Value: leftSec}, &types.Number{Value: rightSec}, "/")
	default:
		return nil, fmt.Errorf("unsupported duration operation: %s", operator)
	}

	// Return in left's unit
	targetFactor := getDurationFactorDecimal(left.Unit)
	resultValue := resultSec.Div(targetFactor)

	return &types.Duration{Value: resultValue, Unit: left.Unit}, nil
}

// evalDurationNumberOperation handles duration * number or duration / number.
func evalDurationNumberOperation(dur *types.Duration, num *types.Number, operator string) (types.Type, error) {
	var result decimal.Decimal

	switch operator {
	case "*":
		result = dur.Value.Mul(num.Value)
	case "/":
		if num.Value.IsZero() {
			return nil, fmt.Errorf("division by zero")
		}
		result = dur.Value.Div(num.Value)
	default:
		return nil, fmt.Errorf("unsupported duration-number operation: %s", operator)
	}

	return &types.Duration{Value: result, Unit: dur.Unit}, nil
}

// evalUnaryOperation performs unary operations (-, +, not).
func evalUnaryOperation(operand types.Type, operator string) (types.Type, error) {
	if arr, ok := operand.(*types.Array); ok {
		return evalArrayUnaryOp(arr, operator)
	}
	// Handle NOT operator on Boolean first
	if operator == "not" {
		if b, ok := operand.(*types.Boolean); ok {
			return types.NewBoolean(!b.Value), nil
		}
		return nil, fmt.Errorf("'not' needs a true/false value, got %s", describeValue(operand))
	}

	if frac, ok := operand.(*types.Fraction); ok {
		switch operator {
		case "-":
			neg := new(big.Rat).Neg(frac.Value)
			f := types.NewFractionFromRat(neg)
			f.Unit = frac.Unit
			return f, nil
		case "+":
			return frac, nil
		default:
			return nil, fmt.Errorf("unknown unary operator: %s", operator)
		}
	}

	if num, ok := operand.(*types.Number); ok {
		switch operator {
		case "-":
			return types.NewNumber(num.Value.Neg()), nil
		case "+":
			return num, nil
		default:
			return nil, fmt.Errorf("unknown unary operator: %s", operator)
		}
	}

	if pct, ok := operand.(*types.Percentage); ok {
		switch operator {
		case "-":
			return types.NewPercentage(pct.Value.Neg()), nil
		case "+":
			return pct, nil
		default:
			return nil, fmt.Errorf("unknown unary operator: %s", operator)
		}
	}

	if cur, ok := operand.(*types.Currency); ok {
		switch operator {
		case "-":
			return types.NewCurrency(cur.Value.Neg(), cur.Symbol), nil
		case "+":
			return cur, nil
		default:
			return nil, fmt.Errorf("unknown unary operator: %s", operator)
		}
	}

	if qty, ok := operand.(*types.Quantity); ok {
		switch operator {
		case "-":
			return &types.Quantity{Value: qty.Value.Neg(), Unit: qty.Unit}, nil
		case "+":
			return qty, nil
		default:
			return nil, fmt.Errorf("unknown unary operator: %s", operator)
		}
	}

	if dur, ok := operand.(*types.Duration); ok {
		switch operator {
		case "-":
			return &types.Duration{Value: dur.Value.Neg(), Unit: dur.Unit}, nil
		case "+":
			return dur, nil
		default:
			return nil, fmt.Errorf("unknown unary operator: %s", operator)
		}
	}

	return nil, fmt.Errorf("can't negate %s", describeValue(operand))
}

// evalComparison performs comparison operations.
func evalComparison(left, right types.Type, operator string) (types.Type, error) {
	// Fraction comparisons: convert to decimal for exact comparison
	if leftFrac, ok := left.(*types.Fraction); ok {
		return evalComparison(fractionToNumber(leftFrac), right, operator)
	}
	if rightFrac, ok := right.(*types.Fraction); ok {
		return evalComparison(left, fractionToNumber(rightFrac), operator)
	}

	// Percentage comparisons
	if leftPct, ok := left.(*types.Percentage); ok {
		if rightPct, ok := right.(*types.Percentage); ok {
			return compareNumbers(leftPct.Value, rightPct.Value, operator), nil
		}
		if rightNum, ok := right.(*types.Number); ok {
			return compareNumbers(leftPct.Value, rightNum.Value, operator), nil
		}
	}
	if leftNum, ok := left.(*types.Number); ok {
		if rightPct, ok := right.(*types.Percentage); ok {
			return compareNumbers(leftNum.Value, rightPct.Value, operator), nil
		}
	}

	// Number comparisons
	if leftNum, ok := left.(*types.Number); ok {
		if rightNum, ok := right.(*types.Number); ok {
			return compareNumbers(leftNum.Value, rightNum.Value, operator), nil
		}
	}

	// Currency comparisons (same currency only)
	if leftCur, ok := left.(*types.Currency); ok {
		if rightCur, ok := right.(*types.Currency); ok {
			if leftCur.Code != rightCur.Code {
				return nil, fmt.Errorf("cannot compare different currencies: %s and %s", leftCur.Code, rightCur.Code)
			}
			return compareNumbers(leftCur.Value, rightCur.Value, operator), nil
		}
	}

	// Boolean comparisons
	if leftBool, ok := left.(*types.Boolean); ok {
		if rightBool, ok := right.(*types.Boolean); ok {
			switch operator {
			case "==":
				return types.NewBoolean(leftBool.Value == rightBool.Value), nil
			case "!=":
				return types.NewBoolean(leftBool.Value != rightBool.Value), nil
			default:
				return nil, fmt.Errorf("unsupported boolean comparison: %s", operator)
			}
		}
	}

	// Period comparisons (v2.0): Period == Period is structural —
	// matching Start.Time AND End.Time. Period vs Date is a type
	// error (not in this branch — falls through to the generic
	// unsupported-comparison error below).
	if leftPeriod, ok := left.(*types.Period); ok {
		if rightPeriod, ok := right.(*types.Period); ok {
			switch operator {
			case "==":
				eq := leftPeriod.Start.Time.Equal(rightPeriod.Start.Time) &&
					leftPeriod.End.Time.Equal(rightPeriod.End.Time)
				return types.NewBoolean(eq), nil
			case "!=":
				eq := leftPeriod.Start.Time.Equal(rightPeriod.Start.Time) &&
					leftPeriod.End.Time.Equal(rightPeriod.End.Time)
				return types.NewBoolean(!eq), nil
			default:
				return nil, fmt.Errorf("unsupported period comparison: %s — periods only support == and !=", operator)
			}
		}
	}

	// Same-kind amounts compare after converting to one unit:
	// 1 km > 500 m, 5 kg == 5000 g, 2 hours > 90 minutes.
	if leftQty, ok := left.(*types.Quantity); ok {
		if rightQty, ok := right.(*types.Quantity); ok {
			if converted, err := convertQuantity(rightQty, leftQty.Unit); err == nil {
				return compareNumbers(leftQty.Value, snapToEqual(leftQty.Value, converted.Value), operator), nil
			}
		}
	}
	if leftDur, ok := left.(*types.Duration); ok {
		if rightDur, ok := right.(*types.Duration); ok {
			return compareNumbers(leftDur.ToSeconds(), rightDur.ToSeconds(), operator), nil
		}
	}

	return nil, comparisonError(left, right, operator)
}

// conversionTolerance is the relative error a float unit conversion can
// leave: 12 inches converts to 0.99999999999999 ft, which is 1 ft.
var conversionTolerance = decimal.New(1, -12)

// snapToEqual returns a when b differs from it only by conversion error,
// so "12 inches == 1 ft" holds. Otherwise it returns b unchanged.
func snapToEqual(a, b decimal.Decimal) decimal.Decimal {
	scale := decimal.Max(a.Abs(), b.Abs())
	if a.Sub(b).Abs().LessThanOrEqual(scale.Mul(conversionTolerance)) {
		return a
	}
	return b
}

// compareNumbers is a helper for numeric comparisons.
func compareNumbers(left, right decimal.Decimal, operator string) *types.Boolean {
	var result bool

	switch operator {
	case ">":
		result = left.GreaterThan(right)
	case "<":
		result = left.LessThan(right)
	case ">=":
		result = left.GreaterThanOrEqual(right)
	case "<=":
		result = left.LessThanOrEqual(right)
	case "==":
		result = left.Equal(right)
	case "!=":
		result = !left.Equal(right)
	}

	return types.NewBoolean(result)
}

// Helper functions

// addMonthsClipped adds months to a time, clipping to the last day of the target
// month when the source day exceeds it. This fixes Go's time.AddDate behavior where
// Jan 31 + 1 month = March 3 (via Feb 31 normalization). Instead, we get Feb 28/29.
func addMonthsClipped(t time.Time, months int) time.Time {
	y, m, d := t.Date()
	targetMonth := time.Month(int(m) + months)
	// Normalize year/month
	targetYear := y + int(targetMonth-1)/12
	targetMonth = (targetMonth-1)%12 + 1
	if targetMonth <= 0 {
		targetMonth += 12
		targetYear--
	}

	// Find last day of target month
	lastDay := time.Date(targetYear, targetMonth+1, 0, 0, 0, 0, 0, time.UTC).Day()
	if d > lastDay {
		d = lastDay
	}

	return time.Date(targetYear, targetMonth, d, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())
}

func durationToDays(dur *types.Duration) int {
	factor := getDurationFactorDecimal(dur.Unit)
	seconds := dur.Value.Mul(factor)
	days := seconds.Div(decimal.NewFromInt(86400)) // seconds per day
	return int(days.IntPart())
}

// getDurationFactorDecimal returns the conversion factor to seconds for a
// duration unit, from the single table in spec/types.
func getDurationFactorDecimal(unit string) decimal.Decimal {
	if f, ok := types.DurationUnitSeconds(unit); ok {
		return f
	}
	return decimal.NewFromInt(1) // fallback to seconds
}

// unsupportedOperationError provides helpful error messages for common type mismatches.
func unsupportedOperationError(left, right types.Type, operator string) error {
	// Quantity * Duration or Duration * Quantity → suggest rate syntax.
	// Other operators get the generic message with their own verb.
	_, leftIsQty := left.(*types.Quantity)
	_, rightIsQty := right.(*types.Quantity)
	_, leftIsDur := left.(*types.Duration)
	_, rightIsDur := right.(*types.Duration)

	if operator == "*" && ((leftIsQty && rightIsDur) || (leftIsDur && rightIsQty)) {
		var qty *types.Quantity
		var dur *types.Duration
		if leftIsQty {
			qty = left.(*types.Quantity)
			dur = right.(*types.Duration)
		} else {
			qty = right.(*types.Quantity)
			dur = left.(*types.Duration)
		}

		// Suggest: "100k users * 1 month" → "100k users/month" or "RATE over 1 month"
		return fmt.Errorf("cannot multiply %s by %s directly\n"+
			"  Hint: To create a rate, use: %v %s/%s\n"+
			"  Hint: To accumulate a rate over time, use: RATE over %s",
			describeValue(left), describeValue(right),
			qty.Value, qty.Unit, dur.Unit,
			dur.String())
	}

	// Generic fallback
	return fmt.Errorf("cannot %s %s and %s",
		operatorVerb(operator), describeValue(left), describeValue(right))
}

// operatorVerb returns a verb for the operator.
func operatorVerb(op string) string {
	switch op {
	case "+":
		return "add"
	case "-":
		return "subtract"
	case "*":
		return "multiply"
	case "/":
		return "divide"
	case "%":
		return "modulo"
	case "^":
		return "exponentiate"
	default:
		return "operate on"
	}
}
