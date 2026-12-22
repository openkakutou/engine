package evaluator

import (
	"reflect"
	"testing"
)

func TestSplitList_KeepsCommasOfParenthesesAndRedirections(t *testing.T) {
	for raw, want := range map[string][]string{
		"10, 5":                                  {"10", "5"},
		"floor(90*root,fvar(0)*root,fvar(3)),10": {"floor(90*root,fvar(0)*root,fvar(3))", "10"},
		"root,fvar(0), 10":                       {"root,fvar(0)", "10"},
		"enemy(1), life , ifelse(var(1), 2, 3)":  {"enemy(1), life", "ifelse(var(1), 2, 3)"},
		"helper(9999) ,var(8)":                   {"helper(9999) ,var(8)"},
		"(1+2), 3":                               {"(1+2)", "3"},
		"7":                                      {"7"},
		"":                                       {""},
		"ceil(13*(2-(var(16)>0))/2),ceil(13*(2-(var(16)>0))/2)": {"ceil(13*(2-(var(16)>0))/2)", "ceil(13*(2-(var(16)>0))/2)"},
	} {
		if got := SplitList(raw); !reflect.DeepEqual(got, want) {
			t.Errorf("SplitList(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestSplitList_RepeatsWithoutAllocating(t *testing.T) {
	raw := "floor(90*root,fvar(0)),10"
	SplitList(raw)
	if n := testing.AllocsPerRun(20, func() { SplitList(raw) }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}

// compiler.go:6153-6168 (argExpression): a comma with nothing after it ends
// the list of a parameter that takes more arguments; "edge = 32," is edge 32.
// Etna and Saiki (XIII) write it.
func TestSplitList_TrailingCommaEndsTheList(t *testing.T) {
	for raw, want := range map[string][]string{
		"32,":       {"32"},
		"32, ":      {"32"},
		"1, 2,":     {"1", "2"},
		"max(1,2),": {"max(1,2)"},
		// What Ikemen GO still refuses stays an empty part for the caller.
		",":    {"", ""},
		",5":   {"", "5"},
		"1,,2": {"1", "", "2"},
		"1,,":  {"1", "", ""},
	} {
		if got := SplitList(raw); !reflect.DeepEqual(got, want) {
			t.Errorf("SplitList(%q) = %q, want %q", raw, got, want)
		}
	}
}

// Real characters write a command name with a Shift-JIS byte that is "]" inside
// the quotes of a Command comparison (Ken, Gouki, Yamazaki of the
// ikemen-quick-versus collection); the brackets and commas of a string are not
// the expression's.
func TestSplitList_StringHoldingBracketsAndCommas_StaysOneExpression(t *testing.T) {
	for _, raw := range []string{
		"ifelse(Command = \"\x93]\x90g1\", 0, ifelse(Command = \"\x93]\x90g2\", 1, 2))",
		`ifelse(Command = "a,b", 0, 1)`,
		`ifelse(Command = "a)b", 0, 1)`,
	} {
		if got := SplitList(raw); len(got) != 1 || got[0] != raw {
			t.Errorf("SplitList(%q) = %q, want the one expression", raw, got)
		}
	}
	if got := SplitList(`1, "a,b"`); len(got) != 2 || got[1] != `"a,b"` {
		t.Errorf("SplitList of a list with a string = %q, want 2 parts", got)
	}
}
