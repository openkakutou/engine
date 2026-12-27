package differential

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

const matchesDir = "../testdata/differential"

// jsonTags lists the JSON field names of a struct type.
func jsonTags(t *testing.T, typ reflect.Type) []string {
	t.Helper()
	var tags []string
	for i := 0; i < typ.NumField(); i++ {
		tag := typ.Field(i).Tag.Get("json")
		if tag == "" {
			t.Fatalf("%s.%s has no json tag", typ.Name(), typ.Field(i).Name)
		}
		name, _, _ := strings.Cut(tag, ",")
		tags = append(tags, name)
	}
	return tags
}

// The Lua module writes the dump the Go side parses: every JSON field of
// Frame, Fighter and what a Detail holds must be a key of the table okdiff.lua
// builds.
func TestOkdiffLua_DefinesEveryTraceField(t *testing.T) {
	lua, err := os.ReadFile(filepath.Join("record", "okdiff.lua"))
	if err != nil {
		t.Fatal(err)
	}
	var tags []string
	for _, one := range []any{Frame{}, Fighter{}, Detail{}, Helper{}, Projectile{}, Explod{}, Sound{}} {
		tags = append(tags, jsonTags(t, reflect.TypeOf(one))...)
	}
	for _, tag := range tags {
		key := regexp.MustCompile(`\b` + regexp.QuoteMeta(tag) + `\s*=`)
		if !key.Match(lua) {
			t.Errorf("okdiff.lua has no %q key", tag)
		}
	}
}

func TestCompareMatch_MalformedTraceFails(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "match.json", sampleMatchJSON)
	writeFile(t, dir, "inputs.txt", "5 - -\n")
	writeFile(t, dir, "ikemen.jsonl", "{broken\n")
	_, err := CompareMatch(dir, referenceDir)
	if err == nil || !strings.Contains(err.Error(), "ikemen.jsonl") {
		t.Errorf("error = %v, want one naming ikemen.jsonl", err)
	}
}

func TestCompareMatch_NoTraceYet(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "match.json", sampleMatchJSON)
	writeFile(t, dir, "inputs.txt", "5 - -\n")
	_, err := CompareMatch(dir, referenceDir)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("error = %v, want a not-exist error so callers can skip", err)
	}
}

func TestCheckBaseline(t *testing.T) {
	base := Baseline{IdenticalFrames: 95, MatchingFrames: 165}
	if err := CheckBaseline("m", Result{IdenticalFrames: 95, MatchingFrames: 165}, base); err != nil {
		t.Errorf("equal figures: %v", err)
	}
	cases := map[string]Result{
		"identical fell":   {IdenticalFrames: 94, MatchingFrames: 165},
		"identical rose":   {IdenticalFrames: 96, MatchingFrames: 165},
		"matching fell":    {IdenticalFrames: 95, MatchingFrames: 160},
		"matching rose":    {IdenticalFrames: 95, MatchingFrames: 170},
		"both moved apart": {IdenticalFrames: 100, MatchingFrames: 150},
	}
	for name, res := range cases {
		t.Run(name, func(t *testing.T) {
			err := CheckBaseline("testdata/differential/m", res, base)
			if err == nil {
				t.Fatal("want an error")
			}
			if !strings.Contains(err.Error(), "go run ./cmd/ikemen-trace compare -update-baseline testdata/differential/m") {
				t.Errorf("error %q does not name the command that updates the baseline", err)
			}
		})
	}
}

// TestDifferential_RecordedMatches compares the engine with the traces
// recorded from Ikemen GO (cmd/ikemen-trace, differential/record) and fails
// when either figure of a match differs from its baseline, in either
// direction, so that the baseline moves with the change that moves it.
func TestDifferential_RecordedMatches(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join(matchesDir, "*", "match.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) == 0 {
		t.Fatal("no match folder under testdata/differential")
	}
	for _, matchFile := range dirs {
		dir := filepath.Dir(matchFile)
		t.Run(filepath.Base(dir), func(t *testing.T) {
			res, err := CompareMatch(dir, referenceDir)
			if err != nil {
				t.Fatal(err)
			}
			baseline, ok, err := ReadBaseline(dir)
			if err != nil {
				t.Fatal(err)
			}
			if !ok {
				t.Fatalf("%s: no baseline.json: run go run ./cmd/ikemen-trace compare -update-baseline %s", res, dir)
			}
			t.Log(res)
			if err := CheckBaseline(filepath.Join("testdata", "differential", filepath.Base(dir)), res, baseline); err != nil {
				t.Error(err)
			}
		})
	}
}
