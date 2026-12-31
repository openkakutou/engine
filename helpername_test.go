package engine

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

func TestTick_HelperName_IsTheOneWrittenOrItsMakers(t *testing.T) {
	prog := orderProgram(nil,
		ctrlWith("Helper", "!IsHelper && Time = 0", map[string]string{"id": "1", "stateno": "0", "name": `"Ball"`}),
		ctrlWith("Helper", "!IsHelper && Time = 0", map[string]string{"id": "2", "stateno": "0"}),
		varFrom("0", "Time = 1", `Helper(1), HelperName = "ball"`),
		varFrom("1", "Time = 1", `Helper(2), HelperName = "kakou's helper"`),
		varFrom("2", "Time = 1", "LastPlayerID"),
		varFrom("3", "Time = 1", "HelperIndex(2), HelperVar(id)"))
	prog.Name = "Kakou"
	state, progs, rts := projMatch(t, prog, 900)
	_, all := runProj(t, state, progs, rts, 3)
	if got, want := [4]int(all[2].Fighters[match.SideP1].Context.Vars[:4]), [4]int{1, 1, 59, 2}; got != want {
		t.Errorf("the first's name, the second's, the last id, the second by its rank: %v, want %v", got, want)
	}
}
