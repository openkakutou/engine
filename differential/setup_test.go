package differential

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Excerpts of Ikemen GO nightly's stages/stage0.def and data/fight.def (the
// values and their layout), with a decoy key in another section of each.
const fakeStage = `[Info]
leftbound = -5
[PlayerInfo]
;--- Player 1 ---
 ;p1startx is typically -70 and p2startx is 70.
p1startx = -70          ;Starting x coordinates
p1starty = 0
;--- Player 2 ---
p2startx = 70
;--- Common ---
leftbound  = -1000 ;Left bound (x-movement)
rightbound =  1000 ;Right bound
[Camera]
boundleft = -125
boundright = 125
tension = 50
boundhigh = -25
verticalfollow = .2
[StageInfo]
zoffset = 190
[Bound]
rightbound = 5
`

const fakeFightDef = `[Lifebar]
ctrl.time = 999
[Round]
start.waittime = 30         ;Time to wait before starting intro
ctrl.time = 50              ;Time players get control after starting fight
over.waittime = 45
over.wintime = 45
over.time = 300
[Other]
over.time = 1
`

func fakeIkemen(t *testing.T, stage, fightDef string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range map[string]string{"stages/stage0.def": stage, "data/fight.def": fightDef} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func setupMatch() Match {
	return Match{
		P1: "chars/kfm/kfm.def", P2: "chars/kfm_zss/kfm_zss.def", Stage: "stages/stage0.def",
		P1X: -70, P2X: 70, LeftBound: -1000, RightBound: 1000,
		Timings: Timings{StartWaitTime: 30, CtrlTime: 50, OverTime: 300},
	}
}

func TestCheckSetup_PassesAndReturnsTheValuesTheRecorderNeeds(t *testing.T) {
	got, err := CheckSetup(setupMatch(), fakeIkemen(t, fakeStage, fakeFightDef))
	if err != nil {
		t.Fatalf("CheckSetup: %v", err)
	}
	want := Setup{Players: [MaxPlayers]string{"chars/kfm/kfm.def", "chars/kfm_zss/kfm_zss.def"}, Stage: "stages/stage0.def"}
	if got != want {
		t.Errorf("setup = %+v, want %+v", got, want)
	}
}

// A key the fight.def leaves out has Ikemen GO's default: a match asking for
// the default passes, one asking for another value fails.
func TestCheckSetup_AKeyTheFightDefLeavesOutIsIkemensDefault(t *testing.T) {
	const bare = "[Round]\nstart.waittime = 30\nctrl.time = 50\n"
	m := setupMatch()
	m.Timings.OverTime = 210
	if _, err := CheckSetup(m, fakeIkemen(t, fakeStage, bare)); err != nil {
		t.Errorf("default over.time: %v", err)
	}
	m.Timings.OverTime = 300
	_, err := CheckSetup(m, fakeIkemen(t, fakeStage, bare))
	if err == nil || !strings.Contains(err.Error(), "over.time") {
		t.Errorf("error = %v, want a mismatch on over.time (default 210)", err)
	}
}

func TestCheckSetup_MismatchesNameTheKeyBothValuesAndTheFile(t *testing.T) {
	cases := map[string]struct {
		edit          func(*Match)
		stage, fight  string
		key, a, b, in string
	}{
		"left bound":          {func(m *Match) { m.LeftBound = -900 }, fakeStage, fakeFightDef, "leftbound", "-900", "-1000", "stage0.def"},
		"right bound":         {func(m *Match) { m.RightBound = 800 }, fakeStage, fakeFightDef, "rightbound", "800", "1000", "stage0.def"},
		"p1 start":            {func(m *Match) { m.P1X = -60 }, fakeStage, fakeFightDef, "p1startx", "-60", "-70", "stage0.def"},
		"p2 start":            {func(m *Match) { m.P2X = 65 }, fakeStage, fakeFightDef, "p2startx", "65", "70", "stage0.def"},
		"ctrl time":           {func(m *Match) { m.Timings.CtrlTime = 40 }, fakeStage, fakeFightDef, "ctrl.time", "40", "50", "fight.def"},
		"over time":           {func(m *Match) { m.Timings.OverTime = 210 }, fakeStage, fakeFightDef, "over.time", "210", "300", "fight.def"},
		"over hit time":       {func(m *Match) { m.Timings.OverHitTime = 25 }, fakeStage, fakeFightDef, "over.hittime", "25", "10", "fight.def"},
		"over force win time": {func(m *Match) { m.Timings.OverForceWinTime = 120 }, fakeStage, fakeFightDef, "over.forcewintime", "120", "900", "fight.def"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			m := setupMatch()
			c.edit(&m)
			_, err := CheckSetup(m, fakeIkemen(t, c.stage, c.fight))
			if err == nil {
				t.Fatal("want an error")
			}
			for _, part := range []string{c.key, c.a, c.b, c.in} {
				if !strings.Contains(err.Error(), part) {
					t.Errorf("error %q lacks %q", err, part)
				}
			}
		})
	}
}

// A 0 in match.json is Ikemen GO's default, 30 for start.waittime, which the
// file's 30 equals.
func TestCheckSetup_ZeroStandsForTheDefault(t *testing.T) {
	m := setupMatch()
	m.Timings.StartWaitTime = 0
	if _, err := CheckSetup(m, fakeIkemen(t, fakeStage, fakeFightDef)); err != nil {
		t.Errorf("CheckSetup: %v", err)
	}
}

func TestCheckSetup_FileAndKeyErrors(t *testing.T) {
	m := setupMatch()
	dir := fakeIkemen(t, fakeStage, fakeFightDef)
	if err := os.Remove(filepath.Join(dir, "data", "fight.def")); err != nil {
		t.Fatal(err)
	}
	if _, err := CheckSetup(m, dir); err == nil || !strings.Contains(err.Error(), "fight.def") {
		t.Errorf("missing fight.def: %v", err)
	}
	m.Stage = "stages/absent.def"
	if _, err := CheckSetup(m, fakeIkemen(t, fakeStage, fakeFightDef)); err == nil || !strings.Contains(err.Error(), "absent.def") {
		t.Errorf("missing stage: %v", err)
	}
	m = setupMatch()
	noKey := strings.Replace(fakeStage, "p2startx = 70", "", 1)
	if _, err := CheckSetup(m, fakeIkemen(t, noKey, fakeFightDef)); err == nil || !strings.Contains(err.Error(), "p2startx") {
		t.Errorf("stage without p2startx: %v", err)
	}
	m.P1 = "../kfm/kfm.def"
	if _, err := CheckSetup(m, fakeIkemen(t, fakeStage, fakeFightDef)); err == nil || !strings.Contains(err.Error(), "../kfm") {
		t.Errorf("p1 outside the characters' folder: %v", err)
	}
}

// A character of the collection is put under chars/ in Ikemen GO (InstallContent).
func TestCheckSetup_ACharacterOfTheCollectionIsUnderChars(t *testing.T) {
	m := setupMatch()
	m.P2 = "Series/Fighter/Fighter.def"
	setup, err := CheckSetup(m, fakeIkemen(t, fakeStage, fakeFightDef))
	if err != nil {
		t.Fatal(err)
	}
	if setup.Players[0] != "chars/kfm/kfm.def" || setup.Players[1] != "chars/Series/Fighter/Fighter.def" {
		t.Errorf("players = %v", setup.Players)
	}
}

// The camera of the match must be the stage's: boundleft, boundright, tension, and the screen
// margins, 15 when the stage gives none (v1.0.0, stage.go:987, 1177, 1211-1217).
func TestCheckSetup_TheCameraIsTheStages(t *testing.T) {
	wide := strings.NewReplacer("boundleft = -125", "boundleft = -272", "boundright = 125", "boundright = 272").Replace(fakeStage)
	m := setupMatch()
	_, err := CheckSetup(m, fakeIkemen(t, wide, fakeFightDef))
	if err == nil || !strings.Contains(err.Error(), "boundleft") {
		t.Errorf("a stage wider than stage0 with no camera in the match: %v", err)
	}
	m.Camera = &StageCamera{BoundLeft: -272, BoundRight: 272, Tension: 50, ScreenMargin: 15, BoundHigh: -25, VerticalFollow: 0.2, GroundLevel: 190}
	_, err = CheckSetup(m, fakeIkemen(t, wide, fakeFightDef))
	if err != nil {
		t.Errorf("the stage's own camera: %v", err)
	}
	m.Camera.ScreenMargin = 20
	_, err = CheckSetup(m, fakeIkemen(t, wide, fakeFightDef))
	if err == nil || !strings.Contains(err.Error(), "screenleft") {
		t.Errorf("another margin: %v", err)
	}
	m.Camera.ScreenMargin, m.Camera.VerticalFollow = 15, 0.95
	_, err = CheckSetup(m, fakeIkemen(t, wide, fakeFightDef))
	if err == nil || !strings.Contains(err.Error(), "verticalfollow") {
		t.Errorf("another vertical follow: %v", err)
	}
	m.Camera.VerticalFollow, m.Camera.GroundLevel = 0.2, 226
	_, err = CheckSetup(m, fakeIkemen(t, wide, fakeFightDef))
	if err == nil || !strings.Contains(err.Error(), "zoffset") {
		t.Errorf("another ground level: %v", err)
	}
}

func teamSetupMatch() Match {
	m := setupMatch()
	m.P3, m.P4 = "chars/kfm/kfm.def", "chars/kfm_zss/kfm_zss.def"
	m.TMode1, m.TMode2 = tmodeSimul, tmodeTag
	m.P3X, m.P4X = -95, 95
	return m
}

func TestCheckSetup_TeamMatchReturnsFourPlayersAndIkemensTeamModes(t *testing.T) {
	got, err := CheckSetup(teamSetupMatch(), fakeIkemen(t, fakeStage, fakeFightDef))
	if err != nil {
		t.Fatalf("CheckSetup: %v", err)
	}
	want := Setup{
		Players: [MaxPlayers]string{"chars/kfm/kfm.def", "chars/kfm_zss/kfm_zss.def", "chars/kfm/kfm.def", "chars/kfm_zss/kfm_zss.def"},
		Stage:   "stages/stage0.def",
		TMode:   [2]int{1, 3},
	}
	if got != want {
		t.Errorf("setup = %+v, want %+v", got, want)
	}
}

// A stage without p3startx and p4startx gives the partners the start of the
// player before them, partnerspacing (25 by default) away from the other side
// (src/stage.go:1348-1352).
func TestCheckSetup_PartnerStartsAreTheStageDefaultsOrItsOwnValues(t *testing.T) {
	m := teamSetupMatch()
	m.P3X, m.P4X = -110, 110
	spaced := strings.Replace(fakeStage, "[PlayerInfo]", "[PlayerInfo]\npartnerspacing = 40", 1)
	if _, err := CheckSetup(m, fakeIkemen(t, spaced, fakeFightDef)); err != nil {
		t.Errorf("partnerspacing 40 gives -110 and 110: %v", err)
	}
	own := strings.Replace(fakeStage, "[PlayerInfo]", "[PlayerInfo]\np3startx = -110\np4startx = 110", 1)
	if _, err := CheckSetup(m, fakeIkemen(t, own, fakeFightDef)); err != nil {
		t.Errorf("own p3startx and p4startx: %v", err)
	}
}

func TestCheckSetup_PartnerStartMismatchNamesTheKeyBothValuesAndTheFile(t *testing.T) {
	m := teamSetupMatch()
	m.P4X = 100
	_, err := CheckSetup(m, fakeIkemen(t, fakeStage, fakeFightDef))
	if err == nil {
		t.Fatal("want an error")
	}
	for _, part := range []string{"p4startx", "95", "100", "stage0.def"} {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("error %q lacks %q", err, part)
		}
	}
}

func TestCheckSetup_PartnerOutsideTheCharactersFolderFails(t *testing.T) {
	m := teamSetupMatch()
	m.P3 = "../kfm/kfm.def"
	if _, err := CheckSetup(m, fakeIkemen(t, fakeStage, fakeFightDef)); err == nil || !strings.Contains(err.Error(), "../kfm") {
		t.Errorf("error = %v, want one naming the character", err)
	}
}
