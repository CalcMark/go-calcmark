package document

import "testing"

// Dividing any value by zero fails its own line with the same message, and the
// lines that don't use it keep their results (go-calcmark#278).
func TestDividingByZeroStaysOnItsLine(t *testing.T) {
	for _, expr := range []string{
		"5 kg / 0", "5 kg / 0%", "5 kg / (1 - 1)", "5 apples / 0", "10 MB / 0",
		"100 MB/s / 0 MB/s", "5 km/hour / 0 km/hour",
		"5 / 0", "$60 / 0", "5 days / 0", "5 kg / 0 kg", "100 MB/s / 0", // already errors
	} {
		t.Run(expr, func(t *testing.T) {
			cb := evaluateSingleBlock(t, "a = 2 kg\ns = "+expr+"\nb = a * 3\n")
			results := cb.Results()
			if len(results) != 3 || results[0] == nil || results[1] != nil || results[2] == nil {
				t.Fatalf("results = %v, want only line 2 to have none", results)
			}
			if got := results[2].String(); got != "6 kg" {
				t.Errorf("line 3 = %q, want 6 kg", got)
			}
			found := false
			for _, d := range cb.Diagnostics() {
				if d.Severity != "error" {
					continue
				}
				if d.Line != 2 || d.Message != "division by zero" {
					t.Errorf("diagnostic %q on line %d, want division by zero on line 2", d.Message, d.Line)
				}
				found = true
			}
			if !found {
				t.Error("no error on line 2")
			}
		})
	}
}

func TestDividingAQuantityStillWorks(t *testing.T) {
	for expr, want := range map[string]string{
		"5 kg / 2": "2.5 kg", "5 kg / 0.5": "10 kg", "0 kg / 5": "0 kg", "100 MB/s / 50 MB/s": "2",
	} {
		if got := evaluateSingleBlock(t, "x = "+expr+"\n").Results()[0].String(); got != want {
			t.Errorf("%s = %s, want %s", expr, got, want)
		}
	}
}
