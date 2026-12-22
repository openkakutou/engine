package zssexec

// Expression is one expression of a parsed block's statements, with the
// block it is in ("Statedef 7", "Function name").
type Expression struct {
	Block string
	Text  string
}

// Expressions lists the conditions, loop bounds, assignments and call
// arguments of every block that parsed, in file order. The parameters of a
// controller are not listed.
// shortcut: controller parameters are left out; list them when a check
// needs them.
func (prog CompiledScript) Expressions() []Expression {
	var list []Expression
	for _, cb := range prog.entries {
		if cb.err != nil {
			continue
		}
		list = appendExpressions(list, cb.desc, cb.stmts)
	}
	return list
}

func appendExpressions(list []Expression, block string, stmts []stmt) []Expression {
	add := func(text string) {
		if text != "" {
			list = append(list, Expression{Block: block, Text: text})
		}
	}
	for _, s := range stmts {
		switch st := s.(type) {
		case *blockStmt:
			list = appendBlockExpressions(list, block, st)
		case letStmt:
			for _, text := range st.exprs {
				add(text)
			}
		case callStmt:
			for _, text := range st.args {
				add(text)
			}
		case exprStmt:
			add(st.expr)
		}
	}
	return list
}

func appendBlockExpressions(list []Expression, block string, b *blockStmt) []Expression {
	for ; b != nil; b = b.els {
		if b.hasCond && b.cond != "" {
			list = append(list, Expression{Block: block, Text: b.cond})
		}
		if b.loop {
			for _, text := range b.forExprs {
				list = append(list, Expression{Block: block, Text: text})
			}
		}
		list = appendExpressions(list, block, b.body)
	}
	return list
}
