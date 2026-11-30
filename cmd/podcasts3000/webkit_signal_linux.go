//go:build linux

package main

/*
#include <signal.h>
*/
import "C"

// configureWebKitGCSignal gives WebKitGTK a signal whose disposition is still
// the default. Go installs handlers for most signals during runtime startup,
// so WebKit would otherwise warn that it is overriding an existing handler.
// This must run before wails.Run initializes the webview.
func configureWebKitGCSignal() {
	C.signal(C.int(webkitGCSignal()), C.SIG_DFL)
}
