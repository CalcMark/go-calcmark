package interpreter

import (
	"testing"

	"github.com/CalcMark/go-calcmark/v2/spec/ast"
)

// TestDowntimeFunctionIntegration - tests the full downtime() function via interpreter
func TestDowntimeFunctionIntegration(t *testing.T) {
	interp := NewInterpreter()

	tests := []struct {
		name         string
		input        *ast.FunctionCall
		expectedUnit string
		expectedVal  string
		expectError  bool
	}{
		{
			name: "downtime(99.9%, month)",
			input: &ast.FunctionCall{
				Name: "downtime",
				Arguments: []ast.Node{
					&ast.NumberLiteral{Value: "0.999"}, // 99.9%
					&ast.Identifier{Name: "month"},
				},
			},
			expectedUnit: "minute",
			expectedVal:  "43.8", // month = year/12 = 730 h; 730 × 60 × 0.001
		},
		{
			name: "downtime(99.99%, year)",
			input: &ast.FunctionCall{
				Name: "downtime",
				Arguments: []ast.Node{
					&ast.NumberLiteral{Value: "0.9999"}, // 99.99%
					&ast.Identifier{Name: "year"},
				},
			},
			expectedUnit: "minute",
			expectedVal:  "52.56",
		},
		{
			name: "downtime(99.999%, day)",
			input: &ast.FunctionCall{
				Name: "downtime",
				Arguments: []ast.Node{
					&ast.NumberLiteral{Value: "0.99999"}, // 99.999%
					&ast.Identifier{Name: "day"},
				},
			},
			expectedUnit: "second",
			expectedVal:  "0.864",
		},
		{
			name: "downtime(99%, week)",
			input: &ast.FunctionCall{
				Name: "downtime",
				Arguments: []ast.Node{
					&ast.NumberLiteral{Value: "0.99"}, // 99%
					&ast.Identifier{Name: "week"},
				},
			},
			expectedUnit: "hour",
			expectedVal:  "1.68",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := interp.evalFunctionCall(tt.input)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			// Check result string representation contains expected values
			resultStr := result.String()
			if !contains(resultStr, tt.expectedVal) {
				t.Errorf("Expected value %s in result, got %s", tt.expectedVal, resultStr)
			}

			if !contains(resultStr, tt.expectedUnit) {
				t.Errorf("Expected unit %s in result, got %s", tt.expectedUnit, resultStr)
			}

			t.Logf("✓ %s = %s", tt.name, resultStr)
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
