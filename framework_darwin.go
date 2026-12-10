//go:build darwin

package main

/*
#cgo LDFLAGS: -framework UniformTypeIdentifiers -framework AppKit
void setDockIcon(const void *bytes, long length);
*/
import "C"

import (
	_ "embed"
	"unsafe"
)

//go:embed build/appicon.png
var dockIcon []byte

func setApplicationIcon() {
	if len(dockIcon) > 0 {
		C.setDockIcon(unsafe.Pointer(&dockIcon[0]), C.long(len(dockIcon)))
	}
}
