package calcmark

import (
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/format/display"
	"github.com/CalcMark/go-calcmark/v2/spec/types"
)

// Usability study (BIZ-S8 runway, DAY-S3 drive time): "cash / burn" and
// "635 miles / 65 mph" failed, so people stripped units with number() and
// put them back with "* 1 month". Dividing an amount by a rate of the
// same kind per unit of time gives how long that amount lasts.
func TestAmountOverTimeRateIsADuration(t *testing.T) {
	cases := []struct {
		src      string
		want     string // numeric value
		unitWord string // the duration's unit, singular
	}{
		{"$420k / ($31k/month)", "13.548", "month"},
		{"cash = $4.2M\nburn = $310k/mo\ncash / burn", "13.548", "month"},
		{"cash = $420k\nburn = $31k per month\ncash / burn", "13.548", "month"},
		{"$1000 / ($50/day)", "20", "day"},
		{"€1000 / (€50/week)", "20", "week"},
		{"1000 USD / ($50/day)", "20", "day"},
		{"635 miles / 65 mph", "9.769", "hour"},
		{"100 km / 50 kph", "2", "hour"},
		{"100 km / (50 km/hour)", "2", "hour"},
		{"100 mi / (50 km/hour)", "3.219", "hour"},
		{"1 TB / (100 MB per second)", "10000", "second"},
		{"distance = 635 miles\nspeed = 65 mph\ndistance / speed", "9.769", "hour"},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			v := evalLast(t, c.src)
			d, ok := v.(*types.Duration)
			if !ok {
				t.Fatalf("%s = %s (%T), want a duration", c.src, display.Format(v), v)
			}
			if !strings.HasPrefix(d.Unit, c.unitWord) {
				t.Errorf("%s unit = %q, want %s", c.src, d.Unit, c.unitWord)
			}
			assertNear(t, c.src, d.Value, c.want)
		})
	}
}

// The duration is an ordinary duration: it converts, compares and
// displays like one typed by hand.
func TestAmountOverTimeRateComposes(t *testing.T) {
	runway := "cash = $420k\nburn = $31k/month\nrunway = cash / burn\n"

	if got := display.Format(evalLast(t, runway+"runway")); got != "13.55 months" {
		t.Errorf("runway displays %q, want %q", got, "13.55 months")
	}

	b, ok := evalLast(t, runway+"runway > 12 months").(*types.Boolean)
	if !ok || !b.Value {
		t.Errorf("runway > 12 months should be true")
	}

	assertNear(t, "runway in years", numericOf(t, evalLast(t, runway+"runway in years")), "1.129")
	assertNear(t, "2 * runway", numericOf(t, evalLast(t, runway+"2 * runway")), "27.097")
}

// A plain number over a rate keeps its old meaning: divide by the rate's
// amount. Only an amount with units becomes a duration.
func TestPlainNumberOverRateIsUnchanged(t *testing.T) {
	v := evalLast(t, "100 / (10/second)")
	if _, ok := v.(*types.Duration); ok {
		t.Fatalf("100 / (10/second) became a duration: %s", display.Format(v))
	}
	assertNear(t, "100 / (10/second)", numericOf(t, v), "10")
}

// Amounts of a different kind than the rate still refuse, with a reason
// that names both values instead of the rate's bare amount.
func TestAmountOverRateOfDifferentKindRefuses(t *testing.T) {
	for _, src := range []string{
		"5 kg / ($10/hour)",
		"€100 / ($10/hour)",
		"100 km / ($10/hour)",
	} {
		t.Run(src, func(t *testing.T) {
			_, err := Eval(src)
			if err == nil {
				t.Fatalf("Eval(%q) succeeded, want an error", src)
			}
			if strings.Contains(err.Error(), "quantity (10 $)") || strings.Contains(err.Error(), "10 $/h") {
				t.Errorf("error leaks the rate's bare amount: %v", err)
			}
		})
	}
}

func TestAmountOverRateOfDifferentKindSaysWhy(t *testing.T) {
	_, err := Eval("5 kg / ($10/hour)")
	want := "can't divide 5 kg by $10.00/h: they measure different things"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("error = %v, want it to contain %q", err, want)
	}
}

// A rate that is not per unit of time (dollars per GB) has no duration
// to give back, so it keeps today's behaviour.
func TestAmountOverNonTimeRateIsNotADuration(t *testing.T) {
	res, err := Eval("$90 / ($0.09/GB)")
	if err == nil {
		if _, ok := res.Value.(*types.Duration); ok {
			t.Fatalf("$90 / ($0.09/GB) became a duration")
		}
	}
}
