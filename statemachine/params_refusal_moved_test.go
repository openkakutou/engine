package statemachine

import (
	"strings"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

// The second slice of the table: ChangeState, SelfState, the position and
// velocity controllers, LifeAdd, LifeSet, PowerAdd, PowerSet, CtrlSet, Turn,
// Gravity, Width and SprPriority. Every case is the controller added to a
// Kung Fu Man run in the Ikemen GO nightly (2026-12-22): refused with the
// message the last column names, or played. The name is the variant's.
// Variants and results: .vibe/decisions/043.
var movedRefusalCases = []refusalCase{
	{"cs_ok", "ChangeState", map[string]string{"value": "0"}, ""},
	{"cs_novalue", "ChangeState", map[string]string{}, "not specified"},
	{"cs_valueblank", "ChangeState", map[string]string{"value": ""}, "not specified"},
	{"cs_value_bad", "ChangeState", map[string]string{"value": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"cs_value_two", "ChangeState", map[string]string{"value": "1, 2"}, "Invalid data: ,"},
	{"cs_value_comma", "ChangeState", map[string]string{"value": "3,"}, "Invalid data: ,"},
	{"cs_ctrl_bad", "ChangeState", map[string]string{"value": "0", "ctrl": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"cs_ctrl_blank", "ChangeState", map[string]string{"value": "0", "ctrl": ""}, ""},
	{"cs_ctrl_ok", "ChangeState", map[string]string{"value": "0", "ctrl": "1"}, ""},
	{"cs_anim_ok", "ChangeState", map[string]string{"value": "0", "anim": "100"}, ""},
	{"cs_anim_blank", "ChangeState", map[string]string{"value": "0", "anim": ""}, "Empty expression"},
	{"cs_anim_bad", "ChangeState", map[string]string{"value": "0", "anim": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"cs_anim_fprefix", "ChangeState", map[string]string{"value": "0", "anim": "F100"}, ""},
	{"cs_anim_sprefix", "ChangeState", map[string]string{"value": "0", "anim": "S100"}, ""},
	{"cs_anim_expr", "ChangeState", map[string]string{"value": "0", "anim": "5000+1"}, ""},
	{"cs_anim_dyn", "ChangeState", map[string]string{"value": "0", "anim": "\"F\", 100"}, ""},
	{"cs_anim_two", "ChangeState", map[string]string{"value": "0", "anim": "1, 2"}, "Invalid data: ,"},
	{"cs_anim_prefixbad", "ChangeState", map[string]string{"value": "0", "anim": "F Foo(1)"}, "not a trigger of Ikemen GO"},
	{"cs_continue_ok", "ChangeState", map[string]string{"value": "0", "continue": "1"}, ""},
	{"cs_continue_bad", "ChangeState", map[string]string{"value": "0", "continue": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"cs_readplayerid_ok", "ChangeState", map[string]string{"value": "0", "readplayerid": "1"}, ""},
	{"cs_readplayerid_bad", "ChangeState", map[string]string{"value": "0", "readplayerid": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"cs_redirect_bad", "ChangeState", map[string]string{"value": "0", "redirectid": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"cs_redirect_blank", "ChangeState", map[string]string{"value": "0", "redirectid": ""}, ""},
	{"ss_ok", "SelfState", map[string]string{"value": "0"}, ""},
	{"ss_novalue", "SelfState", map[string]string{}, "not specified"},
	{"ss_anim_bad", "SelfState", map[string]string{"value": "0", "anim": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"vs_none_ok", "VelSet", map[string]string{}, ""},
	{"vs_x_ok", "VelSet", map[string]string{"x": "1", "y": "2", "z": "3"}, ""},
	{"vs_x_bad", "VelSet", map[string]string{"x": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"vs_y_bad", "VelSet", map[string]string{"y": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"vs_z_bad", "VelSet", map[string]string{"z": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"vs_x_blank", "VelSet", map[string]string{"x": ""}, ""},
	{"vs_x_two", "VelSet", map[string]string{"x": "1, 2"}, "Invalid data: ,"},
	{"vs_redirect_bad", "VelSet", map[string]string{"redirectid": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"va_x_bad", "VelAdd", map[string]string{"x": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"vm_x_bad", "VelMul", map[string]string{"x": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"ps_x_bad", "PosSet", map[string]string{"x": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"pa_x_bad", "PosAdd", map[string]string{"x": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"va_ok", "VelAdd", map[string]string{"x": "1"}, ""},
	{"vm_ok", "VelMul", map[string]string{"x": "1"}, ""},
	{"ps_ok", "PosSet", map[string]string{"x": "1"}, ""},
	{"pa_ok", "PosAdd", map[string]string{"x": "1"}, ""},
	{"la_ok", "LifeAdd", map[string]string{"value": "1"}, ""},
	{"la_novalue", "LifeAdd", map[string]string{}, "not specified"},
	{"la_valueblank", "LifeAdd", map[string]string{"value": ""}, "not specified"},
	{"la_value_bad", "LifeAdd", map[string]string{"value": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"la_value_two", "LifeAdd", map[string]string{"value": "1, 2"}, "Invalid data: ,"},
	{"la_kill_bad", "LifeAdd", map[string]string{"value": "1", "kill": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"la_abs_bad", "LifeAdd", map[string]string{"value": "1", "absolute": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"la_kill_blank", "LifeAdd", map[string]string{"value": "1", "kill": ""}, ""},
	{"la_all_ok", "LifeAdd", map[string]string{"value": "1", "kill": "0", "absolute": "1"}, ""},
	{"ls_ok", "LifeSet", map[string]string{"value": "1"}, ""},
	{"ls_novalue", "LifeSet", map[string]string{}, "not specified"},
	{"ls_value_bad", "LifeSet", map[string]string{"value": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"pwa_ok", "PowerAdd", map[string]string{"value": "1"}, ""},
	{"pwa_novalue", "PowerAdd", map[string]string{}, "not specified"},
	{"pwa_value_bad", "PowerAdd", map[string]string{"value": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"pws_ok", "PowerSet", map[string]string{"value": "1"}, ""},
	{"pws_novalue", "PowerSet", map[string]string{}, "not specified"},
	{"pws_value_bad", "PowerSet", map[string]string{"value": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"cset_ok", "CtrlSet", map[string]string{"value": "1"}, ""},
	{"cset_novalue", "CtrlSet", map[string]string{}, "not specified"},
	{"cset_value_bad", "CtrlSet", map[string]string{"value": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"turn_ok", "Turn", map[string]string{}, ""},
	{"turn_redirect_bad", "Turn", map[string]string{"redirectid": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"turn_extra_ok", "Turn", map[string]string{"value": "Foo(1)"}, ""},
	{"grav_ok", "Gravity", map[string]string{}, ""},
	{"grav_redirect_bad", "Gravity", map[string]string{"redirectid": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"grav_extra_ok", "Gravity", map[string]string{"x": "Foo(1)"}, ""},
	{"w_none", "Width", map[string]string{}, "not specified"},
	{"w_value_ok", "Width", map[string]string{"value": "1, 2"}, ""},
	{"w_value_one_ok", "Width", map[string]string{"value": "1"}, ""},
	{"w_edge_ok", "Width", map[string]string{"edge": "1, 2"}, ""},
	{"w_player_ok", "Width", map[string]string{"player": "1, 2"}, ""},
	{"w_edge_blank", "Width", map[string]string{"edge": ""}, ""},
	{"w_value_bad", "Width", map[string]string{"value": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"w_edge_bad", "Width", map[string]string{"edge": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"w_player_bad", "Width", map[string]string{"player": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"w_value_three", "Width", map[string]string{"value": "1, 2, 3"}, "Invalid data: ,"},
	{"w_edge_three", "Width", map[string]string{"edge": "1, 2, 3"}, "Invalid data: ,"},
	{"w_edge_ok_value_bad", "Width", map[string]string{"edge": "1", "value": "Foo(1)"}, ""},
	{"w_redirect_bad", "Width", map[string]string{"value": "1", "redirectid": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"w_value_blank", "Width", map[string]string{"value": ""}, "not specified"},
	{"sp_none", "SprPriority", map[string]string{}, ""},
	{"sp_value_ok", "SprPriority", map[string]string{"value": "1"}, ""},
	{"sp_value_bad", "SprPriority", map[string]string{"value": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"sp_layerno_bad", "SprPriority", map[string]string{"layerno": "Foo(1)"}, "not a trigger of Ikemen GO"},
	{"sp_layerno_ok", "SprPriority", map[string]string{"layerno": "1"}, ""},
	{"sp_value_blank", "SprPriority", map[string]string{"value": ""}, ""},
	{"sp_value_two", "SprPriority", map[string]string{"value": "1, 2"}, "Invalid data: ,"},
	{"w_edge_leading", "Width", map[string]string{"edge": ",5"}, "Invalid data: ,"},
	{"w_edge_gap", "Width", map[string]string{"edge": "1,,2"}, "Invalid data: ,"},
	{"w_edge_trailing", "Width", map[string]string{"edge": "1,"}, ""},
	{"cs_selfstate_anim_blank", "SelfState", map[string]string{"value": "0", "anim": ""}, "Empty expression"},
	{"cs_anim_fprefixexpr", "ChangeState", map[string]string{"value": "0", "anim": "F 40+1"}, ""},
}

func TestRefusal_SecondSliceParametersIkemenGoRefuses_AreRefusedWithItsWording(t *testing.T) {
	for _, tc := range movedRefusalCases {
		t.Run(tc.name, func(t *testing.T) {
			err := Refusal(cns.Controller{Type: tc.ctrl, Parameters: tc.params}, evaluator.NewParseMemo())
			if tc.refused == "" {
				if err != nil {
					t.Errorf("Refusal = %v, want none: Ikemen GO plays it", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.refused) {
				t.Errorf("Refusal = %v, want an error holding %q", err, tc.refused)
			}
		})
	}
}
