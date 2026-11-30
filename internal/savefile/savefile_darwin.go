//go:build darwin

package savefile

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework UniformTypeIdentifiers
#include <stdlib.h>
#include "savefile_darwin.h"
*/
import "C"

import (
	"errors"
	"unsafe"
)

func choosePath(title, defaultName, ext string) (string, error) {
	cTitle := C.CString(title)
	defer C.free(unsafe.Pointer(cTitle))
	cName := C.CString(defaultName)
	defer C.free(unsafe.Pointer(cName))
	cExt := C.CString(ext)
	defer C.free(unsafe.Pointer(cExt))

	var out *C.char
	if C.gedaChooseSavePath(cTitle, cName, cExt, &out) == 0 {
		return "", nil
	}
	defer C.free(unsafe.Pointer(out))
	return C.GoString(out), nil
}

func reveal(path string) error {
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))
	C.gedaRevealPath(cPath)
	return nil
}

func folderBookmark(path string) (string, error) {
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))

	var message *C.char
	out := C.gedaFolderBookmark(cPath, &message)
	if out == nil {
		if message != nil {
			defer C.free(unsafe.Pointer(message))
			return "", errors.New(C.GoString(message))
		}
		return "", errors.New("create folder bookmark")
	}
	defer C.free(unsafe.Pointer(out))
	return C.GoString(out), nil
}
