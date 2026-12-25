//go:build !unix && !js

package main

import (
	"errors"
	"time"
)

// cpuTime is not read on this system.
func cpuTime() (time.Duration, error) {
	return 0, errors.New("the CPU time of a process is read on Unix and under Node only")
}
