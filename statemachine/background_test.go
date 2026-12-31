package statemachine

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

// recordedBackground writes down what it is asked.
type recordedBackground struct{ asked []string }

func (b *recordedBackground) Count(id int) int { return id + 10 }
func (b *recordedBackground) Read(id, index int, name string) (float64, bool) {
	return 7.5, id == 101 && index == 0
}
func (b *recordedBackground) Change(id, index int, c evaluator.BackgroundChange) {
	b.asked = append(b.asked, fmt.Sprintf("%d/%d %s %s%v", id, index, c.Name, c.Trans, c.Values))
}
func (b *recordedBackground) ChangeControllers(id int, name string, values []*float64) {
	text := fmt.Sprintf("%d %s", id, name)
	for _, v := range values {
		if v == nil {
			text += " -"
			continue
		}
		text += fmt.Sprintf(" %v", *v)
	}
	b.asked = append(b.asked, text)
}

func TestBackgroundControllers_AskTheHost(t *testing.T) {
	for _, c := range []struct {
		controller string
		params     map[string]string
		want       []string
	}{
		{"ModifyStageBG", map[string]string{"id": "50", "delta.x": "0.5", "trans": "addalpha", "alpha": "256,0"},
			[]string{"50/-1 delta.x [0.5 0]", "50/-1 trans addalpha[255 0]"}},
		{"ModifyStageBG", map[string]string{"actionno": "1", "index": "2", "spriteno": "3"}, []string{"-1/2 actionno [1 0]"}},
		{"ModifyBGCtrl", map[string]string{"id": "301", "value": "0", "time": "5,,9"}, []string{"301 time 5 - 9", "301 value 0"}},
	} {
		background := &recordedBackground{}
		ctx := &evaluator.Context{}
		ctx.MatchInfo.Background = background
		if _, err := ApplyController(cns.Controller{Type: c.controller, Parameters: c.params}, ctx, nil); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(background.asked, c.want) {
			t.Errorf("%s %v asked %q, want %q", c.controller, c.params, background.asked, c.want)
		}
	}
}

func TestStageBGVar_ReadsTheHost(t *testing.T) {
	for expr, want := range map[string]float64{
		"StageBGVar(101, 0, actionno)": 7, "StageBGVar(101, 0, delta.x) = 7.5": 1, "StageBGVar(100+1, 0, Pos.X)": 15,
		"NumStageBG": 9, "NumStageBG(5)": 15, "StageBGVar(3, 0, id) = 0": 1,
	} {
		ctx := &evaluator.Context{}
		ctx.MatchInfo.Background = &recordedBackground{}
		ctx.MatchInfo.Stage = &evaluator.StageInfo{LocalScl: 2}
		got, err := evaluator.EvaluateMut(expr, ctx)
		if err != nil || got.Float() != want {
			t.Errorf("%s = %v, %v, want %v", expr, got, err, want)
		}
	}
}
