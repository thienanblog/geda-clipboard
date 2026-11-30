//go:build windows

package savefile

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	comdlg32                 = windows.NewLazySystemDLL("comdlg32.dll")
	procGetSaveFileNameW     = comdlg32.NewProc("GetSaveFileNameW")
	procCommDlgExtendedError = comdlg32.NewProc("CommDlgExtendedError")
)

// openFileName mirrors OPENFILENAMEW. Go lays the fields out with the same
// padding as the C struct on both amd64 and arm64.
type openFileName struct {
	structSize    uint32
	owner         uintptr
	instance      uintptr
	filter        *uint16
	customFilter  *uint16
	maxCustFilter uint32
	filterIndex   uint32
	file          *uint16
	maxFile       uint32
	fileTitle     *uint16
	maxFileTitle  uint32
	initialDir    *uint16
	title         *uint16
	flags         uint32
	fileOffset    uint16
	fileExtension uint16
	defExt        *uint16
	custData      uintptr
	hook          uintptr
	templateName  *uint16
	reserved      uintptr
	reservedInt   uint32
	flagsEx       uint32
}

const (
	ofnOverwritePrompt = 0x00000002
	ofnNoChangeDir     = 0x00000008
	ofnPathMustExist   = 0x00000800
	ofnExplorer        = 0x00080000
)

func choosePath(title, defaultName, ext string) (string, error) {
	// The common dialog runs a modal message loop that must stay on one OS
	// thread for its whole life.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	buf := make([]uint16, windows.MAX_LONG_PATH)
	name, err := windows.UTF16FromString(defaultName)
	if err != nil {
		return "", err
	}
	copy(buf, name)

	// The filter is a list of NUL-separated pairs ending in a double NUL, which
	// UTF16FromString cannot express, so it is built by hand.
	filterText := strings.ToUpper(ext) + " file (*." + ext + ")\x00*." + ext + "\x00\x00"
	filter := utf16.Encode([]rune(filterText))
	titlePtr, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return "", err
	}
	defExt, err := windows.UTF16PtrFromString(ext)
	if err != nil {
		return "", err
	}

	ofn := openFileName{
		filter:  &filter[0],
		file:    &buf[0],
		maxFile: uint32(len(buf)),
		title:   titlePtr,
		flags:   ofnOverwritePrompt | ofnNoChangeDir | ofnPathMustExist | ofnExplorer,
		defExt:  defExt,
	}
	ofn.structSize = uint32(unsafe.Sizeof(ofn))

	ok, _, _ := procGetSaveFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if ok == 0 {
		// Zero with no extended error is a cancel; anything else is a failure.
		if code, _, _ := procCommDlgExtendedError.Call(); code != 0 {
			return "", fmt.Errorf("save dialog failed: 0x%x", code)
		}
		return "", nil
	}
	return windows.UTF16ToString(buf), nil
}

func reveal(path string) error {
	cmd := exec.Command("explorer.exe")
	// Explorer parses its own command line and wants the path quoted after the
	// comma; Go's default quoting wraps the whole argument and Explorer then
	// opens the Documents folder instead of selecting the file.
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + path + `"`}
	return cmd.Start()
}

// Windows has no sandbox to reopen, so a folder path is enough on its own.
func folderBookmark(path string) (string, error) { return "", nil }
