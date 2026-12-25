package evaluator

import "unsafe"

// noEscape is ctx, hidden from the compiler's escape analysis. The compiler moves
// to the heap whatever is given to a function value, because it cannot see what
// the function does with it: here a Context, several kilobytes for each
// fighter's turn. It is right on two conditions:
//   - a compiled expression only passes the Context down as an argument. No
//     pointer into it is kept, neither past its return nor in anything on the
//     heap or in a package variable;
//   - what the Context points to (its lists, maps and snapshots) is on the heap,
//     since the Contexts of redirections keep it: contentsEscape says so to the
//     compiler, and is called with it.
//
// The collector stops the program when either is broken
// (TestEvalMut_AContextOnTheStack_LeavesNoPointerToIt). It compiles to no
// instruction, as strings.Builder's noescape.
//
//go:nosplit
func noEscape(ctx *Context) *Context {
	address := uintptr(unsafe.Pointer(ctx))
	return *(**Context)(unsafe.Pointer(&address))
}

// contentsEscape copies nothing: kept is never on. That it could is what makes the
// compiler put on the heap what a caller's Context points to, and the Context
// itself where it was.
func contentsEscape(ctx *Context) {
	if keptContents.on {
		keptContents.context = *ctx
	}
}

var keptContents struct {
	on      bool
	context Context
}
