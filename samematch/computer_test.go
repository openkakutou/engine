package samematch

import "testing"

// The same match twice is the same, tick for tick: what two versions of the engine
// are compared on says something of them only then.
func TestComputerMatch_PlayedTwice_GivesTheSameDigests(t *testing.T) {
	var runs [2][]uint32
	for i := range runs {
		m, err := NewComputerMatch(referenceDir+"/chars/kfm/kfm.def", referenceDir)
		if err != nil {
			t.Fatal(err)
		}
		for tick := 1; tick <= 500; tick++ {
			if err := m.Step(); err != nil {
				t.Fatalf("tick %d: %v", tick, err)
			}
			runs[i] = append(runs[i], m.Digest())
		}
		if m.runner.Runtimes[0].Context.StateNo == 5900 {
			t.Fatal("the computer has not begun to play")
		}
	}
	for tick := range runs[0] {
		if runs[0][tick] != runs[1][tick] {
			t.Fatalf("tick %d: %08x then %08x", tick+1, runs[0][tick], runs[1][tick])
		}
	}
}

func TestNewComputerMatch_NoSuchCharacter_IsAnError(t *testing.T) {
	if _, err := NewComputerMatch("nowhere/nobody.def", referenceDir); err == nil {
		t.Error("a missing character was loaded")
	}
}

// The matches of the collection's characters are compared by hand between two
// versions (docs/tick-cost.md); here one tick's cost is followed on the reference one.
func BenchmarkComputerMatch_KungFuMan(b *testing.B) {
	m, err := NewComputerMatch(referenceDir+"/chars/kfm/kfm.def", referenceDir)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if err := m.Step(); err != nil {
			b.Fatal(err)
		}
	}
}
