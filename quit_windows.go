package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// A SuperSIM that is quitting owns this event. A new one waits until it is
// gone: before, it met the old one's lock and never opened its window.
const quittingEvent = `Local\` + instanceID + `-quitting`

const exeWord = "supersim" // in the file name of every SuperSIM exe

func markQuitting() {
	name, _ := windows.UTF16PtrFromString(quittingEvent)
	windows.CreateEvent(nil, 1, 0, name) // closed by Windows when the process ends
}

// waitForQuitting waits until no other SuperSIM is quitting, at most max.
func waitForQuitting(max time.Duration) {
	name, _ := windows.UTF16PtrFromString(quittingEvent)
	for end := time.Now().Add(max); time.Now().Before(end); time.Sleep(200 * time.Millisecond) {
		h, err := windows.OpenEvent(windows.SYNCHRONIZE, false, name)
		if err != nil {
			return
		}
		windows.CloseHandle(h)
	}
}

var (
	user32          = windows.NewLazySystemDLL("user32.dll")
	procFindWindow  = user32.NewProc("FindWindowW")
	procSendTimeout = user32.NewProc("SendMessageTimeoutW")
)

// endFrozen ends a SuperSIM that is still running but no longer answers.
// Wails asks the running one to show its window and waits for the answer
// without a limit, so a frozen one would keep this one from ever opening.
func endFrozen() {
	class, _ := windows.UTF16PtrFromString("wails-app-" + instanceID + "-sic")
	title, _ := windows.UTF16PtrFromString("wails-app-" + instanceID + "-siw")
	hwnd, _, _ := procFindWindow.Call(uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)))
	if hwnd == 0 {
		return
	}
	const wmNull, wait = 0, 4000
	var res uintptr
	if ok, _, _ := procSendTimeout.Call(hwnd, wmNull, 0, 0, 0, wait, uintptr(unsafe.Pointer(&res))); ok != 0 {
		return // alive
	}
	var pid uint32
	windows.GetWindowThreadProcessId(windows.HWND(hwnd), &pid)
	if pid == 0 || pid == uint32(os.Getpid()) {
		return
	}
	h, err := windows.OpenProcess(windows.PROCESS_TERMINATE|windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, pid)
	if err != nil {
		return
	}
	defer windows.CloseHandle(h)
	// The window name is ours, but look at the program too before ending it.
	buf := make([]uint16, windows.MAX_LONG_PATH)
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) != nil ||
		!strings.Contains(strings.ToLower(filepath.Base(windows.UTF16ToString(buf[:n]))), exeWord) {
		return
	}
	windows.TerminateProcess(h, 1)
	windows.WaitForSingleObject(h, 5000)
}

// waitForExit waits until the process pid is gone, at most max.
func waitForExit(pid string, max time.Duration) {
	id, err := strconv.ParseUint(pid, 10, 32)
	if err != nil {
		return
	}
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(id))
	if err != nil {
		return
	}
	defer windows.CloseHandle(h)
	windows.WaitForSingleObject(h, uint32(max/time.Millisecond))
}

// killSelf ends the process at once; os.Exit can wait for a stuck library.
func killSelf() { windows.TerminateProcess(windows.CurrentProcess(), 0) }

// Only Linux needs these.
func serveInstance(*App)        {}
func waitDesktop(time.Duration) {}
func hideToMinimise() bool      { return false }
