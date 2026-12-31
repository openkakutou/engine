package statemachine

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
)

func init() {
	registerActing("Dialogue", applyDialogue)
}

var dialogueTextKey = regexp.MustCompile(`^text([0-9]+)$`)

// applyDialogue is the Dialogue controller (Ikemen GO dialogue.Run,
// bytecode.go:12806-12830): the texts text1, text2... in the order of their numbers
// become the character's dialogue lines, the first starting the list again, for
// the fight screen to play before the fight; hidebars and force are kept. A text is
// kept as typed, between its quotes (compiler.go:1575-1584).
// The lines and the force are those of the player of the fighter on, a helper's included (bytecode.go:12007-12033).
func applyDialogue(ctrl cns.Controller, runner, on *evaluator.Context) error {
	player := on.Player()
	var keys []int
	for key := range ctrl.Parameters {
		if m := dialogueTextKey.FindStringSubmatch(strings.ToLower(key)); m != nil {
			n, _ := strconv.Atoi(m[1])
			keys = append(keys, n)
		}
	}
	sort.Ints(keys)
	hide, hasHide, err := evalOptional(ctrl, "hidebars", runner)
	if err != nil {
		return err
	}
	if hasHide {
		runner.Player().DialogueHideBars = hide != 0
	}
	force, hasForce, err := evalOptional(ctrl, "force", runner)
	if err != nil {
		return err
	}
	if hasForce && force != 0 {
		player.DialogueForce = true
	}
	reset := true
	for _, n := range keys {
		raw, ok := lookupFold(ctrl.Parameters, fmt.Sprintf("text%d", n))
		if !ok {
			continue
		}
		text := strings.TrimSpace(raw)
		text = strings.TrimSuffix(strings.TrimPrefix(text, `"`), `"`)
		if reset {
			player.Dialogue = nil
			reset = false
		}
		player.Dialogue = append(player.Dialogue[:len(player.Dialogue):len(player.Dialogue)], text)
	}
	return nil
}

func lookupFold(params map[string]string, key string) (string, bool) {
	for k, v := range params {
		if strings.EqualFold(k, key) {
			return v, true
		}
	}
	return "", false
}
