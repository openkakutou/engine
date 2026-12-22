package evaluator

import (
	"fmt"
	"strings"
	"unicode"
)

// Ikemen GO's tokenizer reads "!" and "=" as two tokens when something stands
// between them (compiler.go:507-520), so the text after "! =" is compiled as an
// operand of its own, where a bare word is a trigger name and an unknown one is
// refused ("Invalid data: h"): Etna's "enemynear,movetype! = H". Two
// "=" operators in a row are refused too ("Contiguous operator: ="). Each form
// below was run in the nightly of 2026-12-22 (.vibe/decisions/044); a form not
// run is not refused here.

// flagTriggers are the triggers Ikemen GO compiles together with the flag
// that follows their comparison (flagTrigger, compiler.go:1401): a bare word
// right after "=" or "!=" is that flag.
var flagTriggers = map[string]bool{
	"movetype": true, "p2movetype": true, "prevmovetype": true,
	"statetype": true, "p2statetype": true, "prevstatetype": true,
	"physics": true, "teammode": true,
}

// operandChecked are the triggers whose comparison with a bare unknown word
// is refused: the flag triggers, and the two numeric ones the nightly ran.
func operandChecked(name string) bool {
	return flagTriggers[name] || name == "stateno" || name == "var"
}

// operatorRefusal returns why Ikemen GO's compiler refuses the operators of a
// .cns expression, or nil.
func operatorRefusal(text string) error {
	inString := false
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c == '"' {
			inString = !inString
			continue
		}
		if inString {
			continue
		}
		switch c {
		case '=':
			if err := contiguousOperator(text, i); err != nil {
				return err
			}
			if err := operandRefusal(text, i); err != nil {
				return err
			}
		}
	}
	return nil
}

// contiguousOperator reports an "=" that follows an operator ending with "=".
func contiguousOperator(text string, i int) error {
	before := strings.TrimRightFunc(text[:i], unicode.IsSpace)
	if strings.HasSuffix(before, "=") {
		return fmt.Errorf("evaluator: Invalid data: contiguous operator = in %q", text)
	}
	return nil
}

// operandRefusal checks the word that follows the comparison whose "=" is at
// text[i].
func operandRefusal(text string, i int) error {
	// The operator: "=", "!=", or "!" then spaces then "=".
	before := strings.TrimRightFunc(text[:i], unicode.IsSpace)
	spacedBang := false
	switch {
	case strings.HasSuffix(before, "!") && len(before) < i:
		spacedBang = true
		before = before[:len(before)-1]
	case strings.HasSuffix(before, "!"):
		before = before[:len(before)-1]
	case strings.HasSuffix(before, ">"), strings.HasSuffix(before, "<"), strings.HasSuffix(before, ":"):
		return nil
	}
	name := triggerBefore(before)
	if !operandChecked(name) {
		return nil
	}
	rest := strings.TrimLeftFunc(text[i+1:], unicode.IsSpace)
	bang, paren := false, false
	for rest != "" && (rest[0] == '!' || rest[0] == '(') {
		bang = bang || rest[0] == '!'
		paren = paren || rest[0] == '('
		rest = strings.TrimLeftFunc(rest[1:], unicode.IsSpace)
	}
	word := leadingWord(rest)
	if word == "" || strings.HasPrefix(strings.TrimLeftFunc(rest[len(word):], unicode.IsSpace), "(") {
		return nil
	}
	if ikemenTriggerNames[strings.ToLower(word)] {
		return nil
	}
	switch {
	case spacedBang:
	case flagTriggers[name]:
		// The flag itself: "movetype = H", "statetype != S".
		if !bang {
			return nil
		}
	case paren:
		return nil
	}
	return fmt.Errorf("evaluator: Invalid data: %q is not a trigger of Ikemen GO", strings.ToLower(word))
}

// triggerBefore is the name of the trigger a comparison follows: the word
// before text's end, or before the parentheses that end it ("var(1)").
func triggerBefore(text string) string {
	text = strings.TrimRightFunc(text, unicode.IsSpace)
	if strings.HasSuffix(text, ")") {
		depth := 0
		for i := len(text) - 1; i >= 0; i-- {
			switch text[i] {
			case ')':
				depth++
			case '(':
				depth--
			}
			if depth == 0 {
				text = text[:i]
				break
			}
		}
	}
	text = strings.TrimRightFunc(text, unicode.IsSpace)
	end := len(text)
	start := end
	for start > 0 && isWordByte(text[start-1]) {
		start--
	}
	return strings.ToLower(text[start:end])
}

// leadingWord is the identifier text starts with, "" when it starts otherwise
// (a digit, a quote).
func leadingWord(text string) string {
	if text == "" || !(text[0] == '_' || unicode.IsLetter(rune(text[0]))) {
		return ""
	}
	end := 0
	for end < len(text) && isWordByte(text[end]) {
		end++
	}
	return text[:end]
}

func isWordByte(b byte) bool {
	return b == '_' || b == '.' || (b >= '0' && b <= '9') || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}
