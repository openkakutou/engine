package main

import (
	"fmt"
	"os"
	"time"
)

// cpuTime is the CPU time of Node's main thread, the one WebAssembly runs on:
// the process's own would count the threads that compile it.
func cpuTime() (time.Duration, error) {
	data, err := os.ReadFile(fmt.Sprintf("/proc/self/task/%d/schedstat", os.Getpid()))
	if err != nil {
		return 0, err
	}
	var ns int64
	if _, err := fmt.Sscan(string(data), &ns); err != nil {
		return 0, err
	}
	return time.Duration(ns), nil
}
