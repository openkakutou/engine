package evaluator

import "unsafe"

// noEscape is ctx, hidden from the compiler's escape analysis. The compiler moves
// to the heap whatever is given to a function value, because it cannot see what
// the function does with it: here a Context, several kilobytes for each
// fighter's turn. It is right because a compiled expression only passes the
// Context down as an argument: it keeps it nowhere, neither past its return nor
// in anything on the heap. It compiles to no instruction, as strings.Builder's
// noescape.
//
//go:nosplit
func noEscape(ctx *Context) *Context {
	address := uintptr(unsafe.Pointer(ctx))
	return *(**Context)(unsafe.Pointer(&address))
}
