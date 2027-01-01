package combat

import "testing"

// A ModifyHitDef writes the parameters it names on a HitDef that is already filled (modifyHitDef.Run, bytecode.go:8366-8383,
// hitDef.runSub): a part of a value it leaves out stays as it was, and what the HitDef filled from the values written is not
// filled again.
func TestHitDefParams_Change_KeepsThePartsLeftOut(t *testing.T) {
	p := ParseHitDef(map[string]string{
		"pausetime": "5, 6", "air.velocity": "-2, -7", "getpower": "30, 15", "redlife": "8, 4", "mindist": "3, 4",
		"score": "2, 9", "unhittabletime": "7, 8",
	})
	p.Change(map[string]string{
		"pausetime": "9", "air.velocity": "-3", "getpower": "40", "redlife": "20", "mindist": "5", "score": "1", "unhittabletime": "1",
	})
	if p.PauseTime != [2]int{9, 6} {
		t.Errorf("pausetime %v, want [9 6]", p.PauseTime)
	}
	if p.AirVelocityX != -3 || p.AirVelocityY != -7 {
		t.Errorf("air.velocity %v %v, want -3 -7", p.AirVelocityX, p.AirVelocityY)
	}
	if p.GetPower != [2]int{40, 15} {
		t.Errorf("getpower %v, want [40 15]", p.GetPower)
	}
	if p.RedLife != [2]int{20, 4} {
		t.Errorf("redlife %v, want [20 4]", p.RedLife)
	}
	if p.MinDist != [2]float64{5, 4} {
		t.Errorf("mindist %v, want [5 4]", p.MinDist)
	}
	if p.Score != [2]float32{1, 9} {
		t.Errorf("score %v, want [1 9]", p.Score)
	}
	if p.UnhittableTime != [2]int{1, 8} {
		t.Errorf("unhittabletime %v, want [1 8]", p.UnhittableTime)
	}
}

// The guard pause time was filled from the pause time when the HitDef ran: changing the pause time does not fill it again.
func TestHitDefParams_Change_DoesNotFillAgain(t *testing.T) {
	p := ParseHitDef(map[string]string{"pausetime": "5, 6"})
	if p.GuardPauseTime != [2]int{5, 6} {
		t.Fatalf("guard.pausetime %v, want the pause time 5 6 to start with", p.GuardPauseTime)
	}
	p.Change(map[string]string{"pausetime": "9, 9"})
	if p.GuardPauseTime != [2]int{5, 6} {
		t.Errorf("guard.pausetime %v after the change, want it as it was, [5 6]", p.GuardPauseTime)
	}
}

// What it does not name stays as it was.
func TestHitDefParams_Change_LeavesWhatItDoesNotNameAlone(t *testing.T) {
	p := ParseHitDef(map[string]string{"ground.hittime": "12", "numhits": "3", "fall": "1"})
	p.Change(map[string]string{"ground.hittime": "20"})
	if p.GroundHitTime != 20 || p.NumHits != 3 || !p.GroundFall {
		t.Errorf("hittime %d, numhits %d, fall %v, want 20, 3, true", p.GroundHitTime, p.NumHits, p.GroundFall)
	}
}
