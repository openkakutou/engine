package evaluator

import "github.com/openkakutou/character/cns"

// RedirectedOp is a controller for To, its parameters the values the fighter that ran it gave them.
type RedirectedOp struct {
	To         TargetRef
	Controller cns.Controller
}
