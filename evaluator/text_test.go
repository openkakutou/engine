package evaluator

import "testing"

// OldSprintf (v1.0.0, common.go:700-753).
func TestFormatC(t *testing.T) {
	for _, c := range []struct {
		format string
		values []any
		want   string
	}{
		{"%i and %u", []any{int32(1), int32(2)}, "1 and 2"},
		{"%04ld%%", []any{int32(7)}, "0007%"},
		{"%.2f", []any{float32(1.5), int32(9)}, "1.50"},
		{"%d", []any{undefinedText{}}, "(Undefined)"},
		{"plain", []any{int32(1)}, "plain"},
		{"end %", nil, "end %!(NOVERB)"},
	} {
		if got := FormatC(c.format, c.values); got != c.want {
			t.Errorf("%q gives %q, want %q", c.format, got, c.want)
		}
	}
}
