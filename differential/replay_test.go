package differential

import (
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/input"
)

// header is the bytes before the frames, written out by hand from the format
// (Ikemen GO src/netplay.go:1030-1100): "IKRPLCFG", u16 2, u32 length of
// the JSON (37 bytes), the JSON, "IKRPLSYN", i32 seed (0x01020304), i32 0.
const wantReplayHeader = "IKRPLCFG" + "\x02\x00" + "\x25\x00\x00\x00" +
	`{"format_version":2,"sync_version":1}` +
	"IKRPLSYN" + "\x04\x03\x02\x01" + "\x00\x00\x00\x00"

// controller is one of the 8 controllers of a frame: u16 input bits then 6
// zero axis bytes.
func controller(low, high byte) string {
	return string([]byte{low, high, 0, 0, 0, 0, 0, 0})
}

func TestEncodeReplay_PinsTheBytesOfATinyScript(t *testing.T) {
	script, err := ParseScript(strings.NewReader("1 R -\n1 - a\n"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(EncodeReplay(script, 0x01020304))

	zero := controller(0, 0)
	frame1 := controller(8, 0) + zero + strings.Repeat(zero, 6)  // P1 R = 8
	frame2 := zero + controller(16, 0) + strings.Repeat(zero, 6) // P2 a = 16
	want := wantReplayHeader + frame1 + frame2
	if got != want {
		t.Errorf("replay bytes differ\n got %q\nwant %q", got, want)
	}
}

func TestEncodeReplay_CombinesBitsAcrossTheWordBoundary(t *testing.T) {
	script, err := ParseScript(strings.NewReader("1 DLx -\n1 - sz\n"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(EncodeReplay(script, 0x01020304))
	frames := got[len(wantReplayHeader):]
	// D=2 + L=4 + x=128 = 134 = 0x86; s=1024 + z=512 = 1536 = 0x0600.
	if c := frames[0:2]; c != "\x86\x00" {
		t.Errorf("P1 bits of frame 1 = %q, want 0x0086", c)
	}
	frame2 := frames[64:]
	if c := frame2[8:10]; c != "\x00\x06" {
		t.Errorf("P2 bits of frame 2 = %q, want 0x0600", c)
	}
}

func TestEncodeReplay_EmptyScriptIsTheHeaderOnly(t *testing.T) {
	if got := string(EncodeReplay([][MaxPlayers]input.TickInput{}, 0x01020304)); got != wantReplayHeader {
		t.Errorf("got %q, want the header only", got)
	}
}

func TestEncodeReplay_CarriesThePartnersOnControllersThreeAndFour(t *testing.T) {
	script, err := ParseScript(strings.NewReader("1 - - R w\n"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(EncodeReplay(script, 0x01020304))
	zero := controller(0, 0)
	// P3 R = 8; P4 w = 4096 = 0x1000.
	want := wantReplayHeader + zero + zero + controller(8, 0) + controller(0, 0x10) + strings.Repeat(zero, 4)
	if got != want {
		t.Errorf("replay bytes differ\n got %q\nwant %q", got, want)
	}
}
