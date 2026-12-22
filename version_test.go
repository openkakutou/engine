package engine

import (
	"os"
	"regexp"
	"testing"
)

func TestVersion_IsTheLatestReleaseOfTheChangelog(t *testing.T) {
	changelog, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	latest := regexp.MustCompile(`(?m)^## \[(\d+\.\d+\.\d+)\]`).FindSubmatch(changelog)
	if latest == nil {
		t.Fatal("CHANGELOG.md has no released version")
	}
	if Version != string(latest[1]) {
		t.Errorf("Version = %q, CHANGELOG.md's latest release is %q", Version, latest[1])
	}
}
