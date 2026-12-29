package engine

import "github.com/openkakutou/engine/v2/evaluator"

// stepTexts ends the tick of the player's texts, of its helpers' and of those that destroyed ones left. A pause holds
// none of them (charTextsUpdate, v1.0.0, system.go:3139-3163).
func stepTexts(rt *FighterRuntime) {
	rt.Context.Texts = evaluator.StepTexts(rt.Context.Texts)
	for i := range rt.Helpers {
		rt.Helpers[i].Context.Texts = evaluator.StepTexts(rt.Helpers[i].Context.Texts)
	}
	rt.leftTexts = evaluator.StepTexts(rt.leftTexts)
}

// EachText calls do with the texts the player and its helpers show.
// shortcut: Ikemen GO draws them in the order they were made, whoever made them; upgrade when two overlap.
func (rt *FighterRuntime) EachText(do func(t *evaluator.Text)) {
	show := func(texts []evaluator.Text) {
		for i := range texts {
			do(&texts[i])
		}
	}
	show(rt.Context.Texts)
	for i := range rt.Helpers {
		show(rt.Helpers[i].Context.Texts)
	}
	show(rt.leftTexts)
}
