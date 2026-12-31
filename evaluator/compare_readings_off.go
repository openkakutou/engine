//go:build !comparereadings

package evaluator

// compared and comparedTrigger give back what they are given: the comparison of readings through
// the copies of the fighters with readings on the fighters themselves is built only with the tag
// comparereadings (compare_readings.go, which goes away with backlog item 146). Each is called once
// when an expression is compiled, never at a reading.

func compared(_ redirectNode, _ code, read readFunc) readFunc { return read }

func comparedTrigger(_ node, c code) code { return c }
