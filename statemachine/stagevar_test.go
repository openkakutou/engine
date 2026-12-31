package statemachine

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

// The fighter's space is the common one, the stage's half as fine: 20 of the first is 10 of the second.
func TestModifyStageVar_GivesTheHostTheStagesOwnUnits(t *testing.T) {
	var asked []string
	ctx := &evaluator.Context{}
	ctx.MatchInfo.Stage = &evaluator.StageInfo{LocalScl: 2}
	ctx.MatchInfo.ChangeStage = func(changes []evaluator.StageChange) {
		for _, c := range changes {
			asked = append(asked, fmt.Sprint(c.Name, c.Values))
		}
	}
	params := map[string]string{
		"camera.boundleft": "-200", "camera.zoomout": "0.5", "camera.boundright": "200.6", "camera.zoomindelay": "12.5", "shadow.fade.range": "-40", "reflection.offset": "4,6",
		"reflection.ydelta": "0.25", "playerinfo.p1startx": "-70", "shadow.color": "1,2,3",
	}
	if _, err := ApplyController(cns.Controller{Type: "ModifyStageVar", Parameters: params}, ctx, nil); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"camera.boundleft[-100]", "camera.boundright[100]", "camera.zoomout[0.5]", "camera.zoomindelay[12]", "playerinfo.p1startx[-70]", "shadow.color[1 2 3]",
		"shadow.fade.range[-20]", "reflection.yscale[0.25]", "reflection.offset[4 3]",
	}
	if !reflect.DeepEqual(asked, want) {
		t.Errorf("asked %q, want %q", asked, want)
	}
}
