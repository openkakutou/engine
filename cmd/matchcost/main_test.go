package main

import (
	"regexp"
	"strings"
	"testing"
)

const (
	reference = "../../testdata/reference"
	kfm       = reference + "/chars/kfm/kfm.def"
)

func TestRun_Digests_WritesOneOfEightDigitsATick(t *testing.T) {
	var out strings.Builder
	if err := run([]string{"-reference", reference, "-digests", "-ticks", "5", kfm}, &out); err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^\S+\t[0-9a-f]{40}\n$`).MatchString(out.String()) {
		t.Errorf("wrote %q, want the character and 5 digests", out.String())
	}
}

func TestRun_Cost_WritesTheTimeOfATick(t *testing.T) {
	var out strings.Builder
	if err := run([]string{"-reference", reference, "-warm", "5", "-ticks", "20", kfm}, &out); err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^\S+\t[0-9.]+ ms\n$`).MatchString(out.String()) {
		t.Errorf("wrote %q, want the character and a time", out.String())
	}
}

func TestRun_ACharacterThatDoesNotLoad_IsSaidAndTheOthersPlay(t *testing.T) {
	var out strings.Builder
	if err := run([]string{"-reference", reference, "-digests", "-ticks", "1", "nobody.def", kfm}, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "nobody.def\trefused: ") || strings.Count(out.String(), "\n") != 2 {
		t.Errorf("wrote %q, want a refusal then the digest", out.String())
	}
}

func TestRun_NothingToPlay_IsAnError(t *testing.T) {
	if err := run([]string{"-ticks", "20"}, &strings.Builder{}); err == nil {
		t.Error("no character, no error")
	}
	if err := run([]string{"-warm", "30", "-ticks", "20", kfm}, &strings.Builder{}); err == nil {
		t.Error("nothing left to measure, no error")
	}
}
