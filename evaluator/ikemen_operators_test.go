package evaluator

import (
	"strings"
	"testing"
)

// Every row is the trigger added to a Kung Fu Man run in the Ikemen GO
// nightly (2026-12-22): refused with the message the last column names ("Invalid
// data: h" is a bare word compiled as a trigger name, "Contiguous operator: ="),
// or played. The name is the variant's (.vibe/decisions/044).
var operatorCases = []struct{ name, expr, refused string }{
	{"b_movetype_nospace", "movetype! = H", "Invalid data"},
	{"b_movetype_space", "movetype ! = H", "Invalid data"},
	{"b_movetype_ne", "movetype != H", ""},
	{"b_movetype_ne_spaces", "movetype  !=  H", ""},
	{"b_stateno_bang", "stateno ! = 100", ""},
	{"b_stateno_bang_adj", "stateno! = 100", ""},
	{"b_time_bang", "time ! = 3", ""},
	{"b_var_bang", "var(1) ! = 2", ""},
	{"b_statetype_bang", "statetype ! = S", "Invalid data"},
	{"b_anim_bang", "anim ! = 5", ""},
	{"b_life_bang", "life ! = 3", ""},
	{"b_bodydist_bang", "p2bodydist x ! = 3", ""},
	{"b_two_spaces", "stateno !  = 100", ""},
	{"b_tab", "stateno !\t= 100", ""},
	{"b_eq_bang_space", "stateno = ! 100", ""},
	{"b_eq_bang_adj", "stateno = !100", ""},
	{"b_not_paren_space", "! (stateno = 100)", ""},
	{"b_not_paren", "!(stateno = 100)", ""},
	{"b_not_space_name", "! ctrl", ""},
	{"b_bang_eq_eq", "stateno ! = = 100", "Invalid data"},
	{"b_ne_eq", "stateno != = 100", "Invalid data"},
	{"b_after_paren", "(stateno) ! = 100", ""},
	{"b_bang_end", "stateno !", ""},
	{"b_in_paren", "(stateno ! = 100)", ""},
	{"b_numbers", "1 ! = 2", ""},
	{"b_bang_lt", "stateno ! < 3", ""},
	{"b_bang_gt", "stateno ! > 3", ""},
	{"b_double_bang", "!! stateno", ""},
	{"b_bang_space_ne", "stateno ! != 100", ""},
	{"b_t2_bang", "stateno ! = 100", ""},
	{"b_hdefattr", "hitdefattr ! = SCA, NA", ""},
	{"f_statetype_nospace", "statetype! = S", "Invalid data"},
	{"f_p2statetype", "p2statetype ! = S", "Invalid data"},
	{"f_prevstatetype", "prevstatetype ! = S", "Invalid data"},
	{"f_p2movetype", "p2movetype ! = H", "Invalid data"},
	{"f_prevmovetype", "prevmovetype ! = H", "Invalid data"},
	{"f_physics", "physics ! = A", "Invalid data"},
	{"f_teammode", "teammode ! = single", "Invalid data"},
	{"f_movetype_redirect_etna", "enemynear,movetype! = H", "Invalid data"},
	{"f_movetype_p2comma", "p2, movetype ! = H", "Invalid data"},
	{"f_movetype_twospaces", "movetype !  = H", "Invalid data"},
	{"f_movetype_tab", "movetype !\t= H", "Invalid data"},
	{"f_movetype_knownrhs", "movetype ! = time", ""},
	{"f_movetype_numrhs", "movetype ! = 1", ""},
	{"f_movetype_lower", "MoveType ! = h", "Invalid data"},
	{"f_movetype_eqbang", "movetype = ! H", "Invalid data"},
	{"f_movetype_eqbang_adj", "movetype = !H", "Invalid data"},
	{"f_movetype_eq", "movetype = H", ""},
	{"f_movetype_bangeqeq", "movetype ! = = H", "Invalid data"},
	{"f_movetype_noteq_paren", "! (movetype = H)", ""},
	{"f_movetype_notnospace", "!(movetype = H)", ""},
	{"f_movetype_both", "movetype ! = H && stateno = 1", "Invalid data"},
	{"f_movetype_inparen", "(movetype ! = H)", "Invalid data"},
	{"f_movetype_afterand", "stateno = 1 && movetype ! = H", "Invalid data"},
	{"f_movetype_list", "movetype ! = H, A", "Invalid data"},
	{"f_movetype_bare", "movetype !", ""},
	{"g_stateno_unknownword", "stateno ! = H", "Invalid data"},
	{"g_stateno_foo", "stateno ! = Foo", "Invalid data"},
	{"g_stateno_knownword", "stateno ! = time", ""},
	{"g_var_unknownword", "var(1) ! = H", "Invalid data"},
	{"g_statetype_numrhs", "statetype ! = 1", ""},
	{"g_statetype_knownrhs", "statetype ! = time", ""},
	{"g_movetype_unknown_longword", "movetype ! = Hit", "Invalid data"},
	{"g_movetype_paren_rhs", "movetype ! = (H)", "Invalid data"},
	{"h_stateno_eqeq_spaced", "stateno = = 100", "Invalid data"},
	{"h_stateno_eqeq", "stateno == 100", "Invalid data"},
	{"h_stateno_geeq", "stateno >= = 3", "Invalid data"},
	{"h_stateno_leeq", "stateno <= = 3", "Invalid data"},
	{"h_stateno_neeq_adj", "stateno != =100", "Invalid data"},
	{"h_statetype_eqbang", "statetype = ! S", "Invalid data"},
	{"h_physics_eqbang", "physics = !A", "Invalid data"},
	{"h_statetype_eq", "statetype = S", ""},
	{"h_movetype_ne_bang", "movetype != !H", "Invalid data"},
	{"h_movetype_eqeq", "movetype = = H", "Invalid data"},
	{"h_movetype_flagword", "movetype = Hit", ""},
	{"h_stateno_eq_bareword", "stateno = H", "Invalid data"},
	{"h_stateno_eqbang_word", "stateno = !H", "Invalid data"},
}

func TestIkemenRefusal_OperatorsIkemenGoRefuses_AreRefused(t *testing.T) {
	for _, tc := range operatorCases {
		t.Run(tc.name, func(t *testing.T) {
			err := IkemenRefusal(tc.expr, false)
			if tc.refused == "" {
				if err != nil {
					t.Errorf("IkemenRefusal(%q) = %v, want none: Ikemen GO plays it", tc.expr, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.refused) {
				t.Errorf("IkemenRefusal(%q) = %v, want an error holding %q", tc.expr, err, tc.refused)
			}
		})
	}
}

func TestParseMemoRefusal_OperatorsIkemenGoRefuses_AreRefusedAsIkemenRefusalDoes(t *testing.T) {
	memo := NewParseMemo()
	for _, tc := range operatorCases {
		want := IkemenRefusal(tc.expr, false)
		got := memo.Refusal(tc.expr)
		if (want == nil) != (got == nil) {
			t.Errorf("%s: Refusal(%q) = %v, IkemenRefusal = %v", tc.name, tc.expr, got, want)
		}
	}
}

func TestIkemenRefusal_BangEqualsInAString_IsNoOperator(t *testing.T) {
	if err := IkemenRefusal(`Command = "a ! = H"`, false); err != nil {
		t.Errorf("IkemenRefusal = %v, want none", err)
	}
}

func TestIkemenRefusal_BangEqualsOfAZssExpression_IsNotRead(t *testing.T) {
	if err := IkemenRefusal("movetype ! = H", true); err != nil {
		t.Errorf("IkemenRefusal(.zss) = %v, want none: the rule was run on .cns triggers only", err)
	}
}
