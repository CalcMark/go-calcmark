package semantic

import (
	"fmt"
	"strings"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
)

// QuantityType represents the type of a physical quantity
type QuantityType string

const (
	QuantityLength      QuantityType = "Length"
	QuantityMass        QuantityType = "Mass"
	QuantityTime        QuantityType = "Time"
	QuantityVolume      QuantityType = "Volume"
	QuantityTemperature QuantityType = "Temperature"
	QuantitySpeed       QuantityType = "Speed"
	QuantityEnergy      QuantityType = "Energy"
	QuantityPower       QuantityType = "Power"
	QuantityUnknown     QuantityType = "Unknown"
)

var unitQuantityTypes = map[string]QuantityType{
	// Length units
	"millimeter": QuantityLength, "millimeters": QuantityLength, "millimetre": QuantityLength, "millimetres": QuantityLength, "mm": QuantityLength,
	"centimeter": QuantityLength, "centimeters": QuantityLength, "centimetre": QuantityLength, "centimetres": QuantityLength, "cm": QuantityLength,
	"meter": QuantityLength, "meters": QuantityLength, "metre": QuantityLength, "metres": QuantityLength, "m": QuantityLength,
	"kilometer": QuantityLength, "kilometers": QuantityLength, "kilometre": QuantityLength, "kilometres": QuantityLength, "km": QuantityLength,
	"inch": QuantityLength, "inches": QuantityLength, "in": QuantityLength,
	"foot": QuantityLength, "feet": QuantityLength, "ft": QuantityLength,
	"yard": QuantityLength, "yards": QuantityLength, "yd": QuantityLength,
	"mile": QuantityLength, "miles": QuantityLength, "mi": QuantityLength,
	"nautical mile": QuantityLength, "nautical miles": QuantityLength, "nmi": QuantityLength,

	// Mass units
	"milligram": QuantityMass, "milligrams": QuantityMass, "mg": QuantityMass,
	"gram": QuantityMass, "grams": QuantityMass, "g": QuantityMass,
	"kilogram": QuantityMass, "kilograms": QuantityMass, "kg": QuantityMass,
	"metric ton": QuantityMass, "metric tons": QuantityMass, "tonne": QuantityMass, "tonnes": QuantityMass, "t": QuantityMass,
	"ounce": QuantityMass, "ounces": QuantityMass, "oz": QuantityMass,
	"pound": QuantityMass, "pounds": QuantityMass, "lb": QuantityMass, "lbs": QuantityMass,

	// Time units (handled separately by duration literals)
	"second": QuantityTime, "seconds": QuantityTime, "s": QuantityTime,
	"minute": QuantityTime, "minutes": QuantityTime, "min": QuantityTime,
	"hour": QuantityTime, "hours": QuantityTime, "h": QuantityTime, "hr": QuantityTime,
	"day": QuantityTime, "days": QuantityTime,
	"week": QuantityTime, "weeks": QuantityTime,
	"month": QuantityTime, "months": QuantityTime,
	"year": QuantityTime, "years": QuantityTime,

	// Volume units
	"milliliter": QuantityVolume, "milliliters": QuantityVolume, "millilitre": QuantityVolume, "millilitres": QuantityVolume, "ml": QuantityVolume, "mL": QuantityVolume,
	"liter": QuantityVolume, "liters": QuantityVolume, "litre": QuantityVolume, "litres": QuantityVolume, "l": QuantityVolume, "L": QuantityVolume,
	"teaspoon": QuantityVolume, "teaspoons": QuantityVolume, "tsp": QuantityVolume,
	"tablespoon": QuantityVolume, "tablespoons": QuantityVolume, "tbsp": QuantityVolume,
	"cup": QuantityVolume, "cups": QuantityVolume,
	"pint": QuantityVolume, "pints": QuantityVolume, "pt": QuantityVolume,
	"quart": QuantityVolume, "quarts": QuantityVolume, "qt": QuantityVolume,
	"gallon": QuantityVolume, "gallons": QuantityVolume, "gal": QuantityVolume,

	// Temperature units
	"celsius": QuantityTemperature, "c": QuantityTemperature, "°c": QuantityTemperature, "degc": QuantityTemperature,
	"fahrenheit": QuantityTemperature, "f": QuantityTemperature, "°f": QuantityTemperature, "degf": QuantityTemperature,
	"kelvin": QuantityTemperature, "k": QuantityTemperature,

	// Speed units
	"m/s": QuantitySpeed, "mps": QuantitySpeed, "meters per second": QuantitySpeed,
	"km/h": QuantitySpeed, "kph": QuantitySpeed, "kmh": QuantitySpeed, "kilometers per hour": QuantitySpeed,
	"mph": QuantitySpeed, "miles per hour": QuantitySpeed,
	"knot": QuantitySpeed, "knots": QuantitySpeed,

	// Energy units
	"joule": QuantityEnergy, "joules": QuantityEnergy, "j": QuantityEnergy,
	"kilojoule": QuantityEnergy, "kilojoules": QuantityEnergy, "kj": QuantityEnergy,
	"calorie": QuantityEnergy, "calories": QuantityEnergy, "cal": QuantityEnergy,
	"kilocalorie": QuantityEnergy, "kilocalories": QuantityEnergy, "kcal": QuantityEnergy,
	"kwh": QuantityEnergy, "kilowatt-hour": QuantityEnergy, "kilowatt-hours": QuantityEnergy,

	// Power units
	"watt": QuantityPower, "watts": QuantityPower, "w": QuantityPower,
	"kilowatt": QuantityPower, "kilowatts": QuantityPower, "kw": QuantityPower,
	"megawatt": QuantityPower, "megawatts": QuantityPower, "mw": QuantityPower,
	"horsepower": QuantityPower, "hp": QuantityPower,
}

// GetQuantityType returns the quantity type for a given unit
func GetQuantityType(unit string) QuantityType {
	if qt, ok := unitQuantityTypes[unit]; ok {
		return qt
	}
	return QuantityUnknown
}

// AreUnitsCompatible checks if two units are compatible for arithmetic
// USER REQUIREMENT: Used for "10 meters + 5 kg" incompatibility detection
func AreUnitsCompatible(unit1, unit2 string) bool {
	if unit1 == "" || unit2 == "" {
		return true // One is a pure number, allow it
	}

	type1 := GetQuantityType(unit1)
	type2 := GetQuantityType(unit2)

	// Same type or unknown types (user-defined units)
	return type1 == type2 || type1 == QuantityUnknown || type2 == QuantityUnknown
}

// checkUnitCompatibility validates the units of a sum or difference.
// USER REQUIREMENT: "10 meters + 5 kg" must produce error
func (c *Checker) checkUnitCompatibility(b *ast.BinaryOp) {
	leftUnit := getNodeUnit(b.Left)
	rightUnit := getNodeUnit(b.Right)

	if !AreUnitsCompatible(leftUnit, rightUnit) {
		leftType, rightType := GetQuantityType(leftUnit), GetQuantityType(rightUnit)
		verb := "add"
		detailed := fmt.Sprintf("Cannot add %s (%s) to %s (%s) - incompatible unit types",
			leftUnit, leftType, rightUnit, rightType)
		if b.Operator == "-" {
			verb = "subtract"
			detailed = fmt.Sprintf("Cannot subtract %s (%s) from %s (%s) - incompatible unit types",
				rightUnit, rightType, leftUnit, leftType)
		}

		c.addDiagnostic(Diagnostic{
			Severity: Error,
			Code:     DiagIncompatibleUnits,
			Message:  fmt.Sprintf("can't %s %s and %s: they measure different things", verb, leftUnit, rightUnit),
			Detailed: detailed,
			Range:    b.Range,
		})
	}

	// Check for mixing binary and decimal data size units
	c.checkDataSizeBaseMixingForUnits(leftUnit, rightUnit)
}

// checkDataSizeBaseMixingForUnits emits a hint if two units mix binary and decimal bases.
func (c *Checker) checkDataSizeBaseMixingForUnits(unit1, unit2 string) {
	if unit1 == "" || unit2 == "" {
		return
	}

	isMixed, message := checkDataSizeBaseMixing(unit1, unit2)
	if isMixed {
		c.addDiagnostic(Diagnostic{
			Severity: Hint,
			Code:     DiagMixedBaseUnits,
			Message:  "mixing binary and decimal data units",
			Detailed: message,
		})
	}
}

// getNodeUnit extracts the unit from a node
func getNodeUnit(node ast.Node) string {
	switch n := node.(type) {
	case *ast.QuantityLiteral:
		return n.Unit
	case *ast.CurrencyLiteral:
		return n.Symbol // Treat currency as a unit
	case *ast.RateLiteral:
		// Extract unit from the amount portion of a rate
		return getNodeUnit(n.Amount)
	default:
		return ""
	}
}

// DataSizeBase represents the numeric base of a data size unit.
type DataSizeBase int

const (
	// DataSizeBaseNone indicates the unit is not a data size unit.
	DataSizeBaseNone DataSizeBase = iota
	// DataSizeBaseBinary indicates 1024-based units (KiB, MiB, GiB, etc.)
	DataSizeBaseBinary
	// DataSizeBaseDecimal indicates 1000-based units (kbps, Mbps, Gbps, Kbit, etc.)
	DataSizeBaseDecimal
)

var dataSizeUnitBases = map[string]DataSizeBase{
	// Explicit binary units (IEC): KiB, MiB, GiB, TiB, PiB, EiB
	// These are unambiguously 1024-based
	"kib": DataSizeBaseBinary, "mib": DataSizeBaseBinary, "gib": DataSizeBaseBinary,
	"tib": DataSizeBaseBinary, "pib": DataSizeBaseBinary, "eib": DataSizeBaseBinary,
	"kibibyte": DataSizeBaseBinary, "mebibyte": DataSizeBaseBinary, "gibibyte": DataSizeBaseBinary,
	"tebibyte": DataSizeBaseBinary, "pebibyte": DataSizeBaseBinary, "exbibyte": DataSizeBaseBinary,
	"kibibit": DataSizeBaseBinary, "mebibit": DataSizeBaseBinary, "gibibit": DataSizeBaseBinary,
	"tebibit": DataSizeBaseBinary,

	// Decimal (SI) units: KB/MB/GB/TB bytes and kbit/Mbps-style bits.
	// All are 1000-based, as disk and network vendors use them.
	"kbit": DataSizeBaseDecimal, "mbit": DataSizeBaseDecimal, "gbit": DataSizeBaseDecimal, "tbit": DataSizeBaseDecimal,
	"bps": DataSizeBaseDecimal, "kbps": DataSizeBaseDecimal, "mbps": DataSizeBaseDecimal, "gbps": DataSizeBaseDecimal, "tbps": DataSizeBaseDecimal,
	"kilobit": DataSizeBaseDecimal, "megabit": DataSizeBaseDecimal, "gigabit": DataSizeBaseDecimal, "terabit": DataSizeBaseDecimal,
	"kb": DataSizeBaseDecimal, "mb": DataSizeBaseDecimal, "gb": DataSizeBaseDecimal, "tb": DataSizeBaseDecimal, "pb": DataSizeBaseDecimal, "eb": DataSizeBaseDecimal,
	"kilobyte": DataSizeBaseDecimal, "megabyte": DataSizeBaseDecimal, "gigabyte": DataSizeBaseDecimal, "terabyte": DataSizeBaseDecimal,
	"petabyte": DataSizeBaseDecimal, "exabyte": DataSizeBaseDecimal,
}

// GetDataSizeBase returns the numeric base for a data size unit.
// Returns DataSizeBaseNone if the unit is not a recognized data size unit.
func GetDataSizeBase(unit string) DataSizeBase {
	if base, ok := dataSizeUnitBases[strings.ToLower(unit)]; ok {
		return base
	}
	return DataSizeBaseNone
}

// IsDataSizeUnit checks if a unit is a data size unit (bytes or bits).
func IsDataSizeUnit(unit string) bool {
	return GetDataSizeBase(unit) != DataSizeBaseNone || isBaseDataUnit(unit)
}

// isBaseDataUnit checks if a unit is a base data unit (bit or byte without prefix).
func isBaseDataUnit(unit string) bool {
	lower := strings.ToLower(unit)
	return lower == "bit" || lower == "bits" || lower == "byte" || lower == "bytes"
}

// checkDataSizeBaseMixing checks if two units are mixing binary and decimal bases,
// and returns a hint message if they are.
func checkDataSizeBaseMixing(unit1, unit2 string) (bool, string) {
	base1 := GetDataSizeBase(unit1)
	base2 := GetDataSizeBase(unit2)

	// Only emit hint when mixing binary and decimal
	if (base1 == DataSizeBaseBinary && base2 == DataSizeBaseDecimal) ||
		(base1 == DataSizeBaseDecimal && base2 == DataSizeBaseBinary) {

		var binaryUnit, decimalUnit string
		if base1 == DataSizeBaseBinary {
			binaryUnit = unit1
			decimalUnit = unit2
		} else {
			binaryUnit = unit2
			decimalUnit = unit1
		}

		return true, fmt.Sprintf(
			"Mixing %s (binary, 1024-based) with %s (decimal, 1000-based). "+
				"Binary units like KiB/MiB/GiB use powers of 1024, while KB/MB/GB and Mbps use powers of 1000. "+
				"This may cause unexpected results.",
			binaryUnit, decimalUnit)
	}

	return false, ""
}
