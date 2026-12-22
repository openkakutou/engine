package evaluator

import "strings"

// ParseMemo parses each distinct text of a .cns trigger once, for the length
// of one character load: the check of what Ikemen GO refuses and the
// resolving of the controllers (statemachine.CompileStatesWith) read the same
// parse, and a character that writes the same line thousands of times holds
// one Expression for it. It is not the package's parse cache: it is dropped
// with the load, and shares a line only with the lines of the same load.
// Unsynchronized, like the caches.
type ParseMemo struct {
	lines map[string]memoLine
	// parses counts the real parses, for the test that pins "once".
	parses int
}

type memoLine struct {
	expr *Expression
	err  error
}

// NewParseMemo returns an empty memo.
func NewParseMemo() *ParseMemo {
	return &ParseMemo{lines: map[string]memoLine{}}
}

// Parse is the package's Parse of line, memoized: the same Expression for the
// same text, and the same error for a text that does not parse.
func (m *ParseMemo) Parse(line string) (*Expression, error) {
	memo, ok := m.lines[line]
	if !ok {
		m.parses++
		expr, err := Parse(line)
		memo = memoLine{expr: expr, err: err}
		m.lines[line] = memo
	}
	return memo.expr, memo.err
}

// Refusal is IkemenRefusal(line, false) reading the memoized parse. A line
// with spaces around it is parsed trimmed, as IkemenRefusal does, since the
// engine's own parse of the untrimmed line may differ (a full-width space).
func (m *ParseMemo) Refusal(line string) error {
	text := strings.TrimSpace(line)
	if err := unmatchedCloser(text); err != nil {
		return err
	}
	if err := operatorRefusal(text); err != nil {
		return err
	}
	if text != line {
		m.parses++
		e, err := parse(text, false)
		return refusalOfParse(text, e, err)
	}
	e, err := m.Parse(line)
	return refusalOfParse(text, e, err)
}
