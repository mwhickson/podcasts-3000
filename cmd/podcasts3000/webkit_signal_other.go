//go:build !linux

package main

// configureWebKitGCSignal is Linux-specific: GTK/WebKit on other platforms
// does not use JSC_SIGNAL_FOR_GC thread suspension.
func configureWebKitGCSignal() {}
