package evaluator

import "testing"

func TestHelperVar_ReadsWhatTheHelperWasMadeWith(t *testing.T) {
	ctx := Context{IsHelper: true, HelperID: 42, KeyCtrl: [3]bool{true}, MadeWith: HelperParams{ClsnProxy: true, OwnPal: true, Preserve: true}}
	for name, want := range map[string]float64{
		"ID": 42, "HelperType": 1, "KeyCtrl": 1, "ClsnProxy": 1, "OwnPal": 1, "Preserve": 1, "OwnClsnScale": 0, "OwnProjectile": 0,
	} {
		if got := evalFloat(t, "HelperVar("+name+")", ctx); got != want {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
}

func TestHelperVar_GivesTheHelperTypeAsANumber(t *testing.T) {
	for want, ctx := range map[float64]Context{
		1: {IsHelper: true}, 2: {IsHelper: true, PlayerType: true}, 3: {IsHelper: true, MadeWith: HelperParams{IsProjectile: true}},
	} {
		if got := evalFloat(t, "HelperVar(HelperType)", ctx); got != want {
			t.Errorf("HelperType = %v, want %v", got, want)
		}
	}
}

func TestHelperVar_IsReadThroughARedirection(t *testing.T) {
	helper := Opponent{Valid: true, IsHelper: true, HelperID: 7, PlayerType: true, KeyCtrl: [3]bool{true}, MadeWith: HelperParams{OwnClsnScale: true}}
	ctx := Context{Helpers: []Opponent{helper}}
	for text, want := range map[string]float64{
		"Helper(7), HelperVar(HelperType)": 2, "Helper(7), HelperVar(KeyCtrl)": 1, "Helper(7), HelperVar(OwnClsnScale)": 1,
	} {
		if got := evalFloat(t, text, ctx); got != want {
			t.Errorf("%s = %v, want %v", text, got, want)
		}
	}
}

func TestHelperVar_OfAPlayerIsUndefined(t *testing.T) {
	v, err := Evaluate("HelperVar(ID)", Context{HelperID: 3})
	if err != nil || v.Kind != KindUndefined {
		t.Errorf("HelperVar(ID) = %v, %v, want undefined", v, err)
	}
}

func TestHelperVar_RefusesWhatIsNoVariable(t *testing.T) {
	for _, text := range []string{"HelperVar(Life)", "HelperVar(3)", "HelperVar(ID, 1)"} {
		if _, err := Evaluate(text, Context{IsHelper: true}); err == nil {
			t.Errorf("%s: no error", text)
		}
	}
}
