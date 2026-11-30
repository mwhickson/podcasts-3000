package main

import (
	"os"
	"strconv"
	"strings"
)

const webkitDefaultGCSignal = 10 // SIGUSR1 on Linux

// webkitGCSignal returns the signal number WebKitGTK will use for JSC GC
// thread suspension. WebKit falls back to SIGUSR1 when the environment
// variable is missing or is not a positive integer.
func webkitGCSignal() int {
	value := strings.TrimSpace(os.Getenv("JSC_SIGNAL_FOR_GC"))
	if value == "" {
		return webkitDefaultGCSignal
	}
	number, err := strconv.Atoi(value)
	if err != nil || number <= 0 {
		return webkitDefaultGCSignal
	}
	return number
}
