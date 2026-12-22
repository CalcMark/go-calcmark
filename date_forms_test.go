package calcmark

import (
	"strings"
	"testing"

	"github.com/CalcMark/go-calcmark/v2/format/display"
	"github.com/CalcMark/go-calcmark/v2/spec/document"
	"github.com/CalcMark/go-calcmark/v2/spec/semantic"
)

// Spec: #224. Reported 2026-12-21 on calcmark.app: `start_date: Jan 3, 2027`
// in frontmatter globals failed with a parser-column error. Dates read the
// way people write them, including the form CalcMark prints.

func evalValue(t *testing.T, src string) string {
	t.Helper()
	result, err := Eval(src)
	if err != nil {
		t.Fatalf("%q: unexpected error: %v", src, err)
	}
	if result == nil || result.Value == nil {
		t.Fatalf("%q: no value", src)
	}
	return display.DefaultFormatter().Format(result.Value)
}

// D1: a comma before the year, short or long month names.
func TestDateForms_CommaBeforeYear(t *testing.T) {
	for _, src := range []string{
		"d = Jan 3, 2027",
		"d = January 3, 2027",
		"d = Jan 3,2027",
		"d = Jan 3 2027",
	} {
		if got := evalValue(t, src); got != "Sun, Jan 3, 2027" {
			t.Errorf("%q = %q, want Sun, Jan 3, 2027", src, got)
		}
	}
	if got := evalValue(t, "d = Jan 3, 2027 + 1 week"); got != "Sun, Jan 10, 2027" {
		t.Errorf("date arithmetic after a comma date = %q", got)
	}
}

// D1 must not break commas that separate arguments or group thousands.
func TestDateForms_OtherCommasUnchanged(t *testing.T) {
	cases := map[string]string{
		"x = max(1, 2)":    "2",
		"x = 1,000 + 1":    "1001",
		"x = max(3, 2027)": "2027",
	}
	for src, want := range cases {
		if got := strings.ReplaceAll(evalValue(t, src), ",", ""); got != want {
			t.Errorf("%q = %q, want %q", src, got, want)
		}
	}
}

// D2: the weekday form CalcMark prints reads back as the same date.
func TestDateForms_LeadingWeekday(t *testing.T) {
	for _, src := range []string{
		"d = Sun, Jan 3, 2027",
		"d = Sunday, January 3, 2027",
		"d = Sun Jan 3 2027",
	} {
		if got := evalValue(t, src); got != "Sun, Jan 3, 2027" {
			t.Errorf("%q = %q, want Sun, Jan 3, 2027", src, got)
		}
	}
}

// D2: a weekday that doesn't match the date says which day it is.
func TestDateForms_WrongWeekdayIsAnError(t *testing.T) {
	const want = "Jan 3, 2027 is a Sunday, not a Monday"
	result, err := Eval("d = Mon, Jan 3, 2027\n")
	if err != nil && strings.Contains(err.Error(), want) {
		return
	}
	if result != nil {
		for _, d := range result.Diagnostics {
			if d.Severity == Error && strings.Contains(d.Message, want) {
				return
			}
		}
	}
	t.Errorf("expected the error %q, got err=%v result=%+v", want, err, result)
}

// D2 round trip: every date CalcMark prints parses back to itself.
func TestDateForms_PrintedDateRoundTrips(t *testing.T) {
	for _, src := range []string{"d = Feb 29 2028", "d = Dec 31 2026", "d = Jul 4 2027"} {
		printed := evalValue(t, src)
		if again := evalValue(t, "d = "+printed); again != printed {
			t.Errorf("%q printed %q, which reads back as %q", src, printed, again)
		}
	}
}

// D3: an ISO date is a date, not a subtraction.
func TestDateForms_ISODate(t *testing.T) {
	if got := evalValue(t, "d = 2027-01-03"); got != "Sun, Jan 3, 2027" {
		t.Errorf("2027-01-03 = %q, want Sun, Jan 3, 2027", got)
	}
	if got := evalValue(t, "x = 2027 - 1 - 3"); got != "2,023" {
		t.Errorf("spaced subtraction = %q, want 2,023", got)
	}
}

// D1-D3 in frontmatter globals, the reported document included. YAML reads an
// unquoted ISO date as a timestamp; it must still be the date.
func TestDateForms_InGlobals(t *testing.T) {
	cases := map[string]string{
		"Jan 3, 2027":      "Sun, Jan 10, 2027",
		"Sun, Jan 3, 2027": "Sun, Jan 10, 2027",
		"2027-01-03":       "Sun, Jan 10, 2027",
	}
	for value, want := range cases {
		src := "---\ncalcmark:\n  mode: embedded\n  globals:\n    start_date: " + value + "\n---\n\nquiet_period = @globals.start_date + 1 week\n"
		if got := evalValue(t, src); got != want {
			t.Errorf("start_date: %s → %q, want %q", value, got, want)
		}
	}
}

// D4: a global CalcMark can't read is flagged on its own frontmatter line.
func TestCheckFrontmatter_FlagsUnreadableGlobalOnItsLine(t *testing.T) {
	src := "---\nglobals:\n  ok: $5\n  start_date: 3rd of Jan\n---\n"
	fm, _, err := document.ParseFrontmatter(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	diags := semantic.CheckFrontmatter(*fm)
	if len(diags) != 1 {
		t.Fatalf("want 1 diagnostic, got %+v", diags)
	}
	d := diags[0]
	if d.Range == nil || d.Range.Start.Line != 4 {
		t.Errorf("diagnostic range = %+v, want line 4 (the start_date line)", d.Range)
	}
	if !strings.Contains(d.Message, "start_date") {
		t.Errorf("message %q should name the global", d.Message)
	}
}

// D5: messages say what to type, never parser internals.
func TestGlobalValueMessages_SayWhatToType(t *testing.T) {
	cases := map[string]string{
		"3rd of Jan": "A date looks like Jan 3, 2027.",
		"5 + 3":      "Use a single value here, not a calculation",
		"hello":      "Values look like",
	}
	for value, want := range cases {
		_, err := document.ParseGlobals(map[string]string{"x": value})
		if err == nil {
			t.Errorf("%q: expected an error", value)
			continue
		}
		msg := err.Error()
		if !strings.Contains(msg, want) {
			t.Errorf("%q: message %q, want it to contain %q", value, msg, want)
		}
		for _, jargon := range []string{"parse error", "column", "expected newline", "literal"} {
			if strings.Contains(msg, jargon) {
				t.Errorf("%q: message %q contains %q", value, msg, jargon)
			}
		}
	}
}

// The examples the messages suggest must themselves read.
func TestGlobalValueExamplesRead(t *testing.T) {
	for _, v := range []string{"42", "8%", "$1,200", "10 km", "3 weeks", "Jan 3, 2027", "$50/hour"} {
		if _, err := document.ParseGlobals(map[string]string{"x": v}); err != nil {
			t.Errorf("example %q does not read: %v", v, err)
		}
	}
}

// The use site names the global once and says what to type.
func TestDateForms_UseSiteMessage(t *testing.T) {
	src := "---\nglobals:\n  start_date: 3rd of Jan\n---\nq = @globals.start_date + 1 week\n"
	_, err := Eval(src)
	if err == nil {
		t.Fatal("expected an error")
	}
	want := `@globals.start_date: CalcMark can't read "3rd of Jan" as a value. A date looks like Jan 3, 2027.`
	if !strings.Contains(err.Error(), want) {
		t.Errorf("error %q, want it to contain %q", err.Error(), want)
	}
}

// Weekday names stay what they were outside a date: variables named after
// a weekday abbreviation, and bare weekdays as relative dates.
func TestDateForms_WeekdayWordsElsewhereUnchanged(t *testing.T) {
	cases := map[string]string{
		"sun = 5\nx = sun * 2\n": "10",
		"mon = 3\nx = mon + 1\n": "4",
	}
	for src, want := range cases {
		if got := evalValue(t, src); got != want {
			t.Errorf("%q = %q, want %q", src, got, want)
		}
	}
	for _, src := range []string{"d = next Friday", "d = sunday"} {
		result, err := Eval(src)
		if err != nil || result == nil || result.Value == nil {
			t.Errorf("%q: want a date, got err=%v", src, err)
		}
	}
}
