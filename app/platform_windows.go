//go:build windows

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const createNoWindow = 0x08000000
const createNewConsole = 0x00000010

func hide(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}
func console(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNewConsole} }

var user32 = syscall.NewLazyDLL("user32.dll")
var find = user32.NewProc("FindWindowW")

func hwnd(t string) uintptr {
	p, _ := syscall.UTF16PtrFromString(t)
	v, _, _ := find.Call(0, uintptr(unsafe.Pointer(p)))
	return v
}
func showError(s string) {
	p, _ := syscall.UTF16PtrFromString(s)
	t, _ := syscall.UTF16PtrFromString("KitePlus LiveStream")
	user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(t)), 0x10)
}

var pinMu sync.Mutex
var awakeHandle uintptr
var pinnedHWND uintptr
var kernel32 = syscall.NewLazyDLL("kernel32.dll")

// Power requests are process-owned, not permanent system power settings.
func releaseAwakeLocked() {
	if awakeHandle != 0 {
		kernel32.NewProc("PowerClearRequest").Call(awakeHandle, 0)
		kernel32.NewProc("PowerClearRequest").Call(awakeHandle, 1)
		syscall.CloseHandle(syscall.Handle(awakeHandle))
		awakeHandle = 0
	}
	pinnedHWND = 0
}
func acquireAwakeLocked(h uintptr) error {
	if awakeHandle != 0 && pinnedHWND == h {
		return nil
	}
	releaseAwakeLocked()
	reason, _ := syscall.UTF16PtrFromString("KitePlus pinned trading window")
	ctx := struct {
		Version, Flags uint32
		Reason         *uint16
		Padding        [16]byte
	}{Version: 0, Flags: 1, Reason: reason}
	handle, _, e := kernel32.NewProc("PowerCreateRequest").Call(uintptr(unsafe.Pointer(&ctx)))
	if handle == 0 || handle == ^uintptr(0) {
		return fmt.Errorf("Keep Awake request failed: %v", e)
	}
	for _, kind := range []uintptr{0, 1} {
		ok, _, err := kernel32.NewProc("PowerSetRequest").Call(handle, kind)
		if ok == 0 {
			syscall.CloseHandle(syscall.Handle(handle))
			return fmt.Errorf("Keep Awake failed: %v", err)
		}
	}
	awakeHandle, pinnedHWND = handle, h
	go watchPinned(h, handle)
	return nil
}
func watchPinned(h, handle uintptr) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		pinMu.Lock()
		if awakeHandle != handle || pinnedHWND != h {
			pinMu.Unlock()
			return
		}
		valid, _, _ := user32.NewProc("IsWindow").Call(h)
		style, _, _ := user32.NewProc("GetWindowLongPtrW").Call(h, uintptr(0xfffffff4))
		if valid == 0 || style&8 == 0 {
			releaseAwakeLocked()
			pinMu.Unlock()
			return
		}
		pinMu.Unlock()
	}
}
func releaseAwake() { pinMu.Lock(); defer pinMu.Unlock(); releaseAwakeLocked() }
func pinWindow(t string, on bool) error {
	pinMu.Lock()
	defer pinMu.Unlock()
	h := hwnd(t)
	if h == 0 {
		return errors.New("Window not found; use the native window controls")
	}
	after := ^uintptr(0)
	if !on {
		after = ^uintptr(1)
	}
	v, _, _ := user32.NewProc("SetWindowPos").Call(h, after, 0, 0, 0, 0, 0x13)
	if v == 0 {
		return errors.New("Pin failed")
	}
	if !on {
		releaseAwakeLocked()
		return nil
	}
	if err := acquireAwakeLocked(h); err != nil {
		user32.NewProc("SetWindowPos").Call(h, ^uintptr(1), 0, 0, 0, 0, 0x13)
		return err
	}
	return nil
}
func pinStatus() bool { pinMu.Lock(); defer pinMu.Unlock(); return awakeHandle != 0 }
func closeWindow(t string) {
	if h := hwnd(t); h != 0 {
		user32.NewProc("PostMessageW").Call(h, 0x10, 0, 0)
	}
}
func launch(url, root, token string) error {
	paths := []string{filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "Edge", "Application", "msedge.exe"), filepath.Join(os.Getenv("ProgramFiles"), "Microsoft", "Edge", "Application", "msedge.exe"), filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Edge", "Application", "msedge.exe")}
	if p, e := exec.LookPath("msedge.exe"); e == nil {
		paths = append(paths, p)
	}
	for _, p := range paths {
		if st, e := os.Stat(p); e == nil && !st.IsDir() {
			c := exec.Command(p, "--app="+url, "--user-data-dir="+filepath.Join(root, "livestream-edge-profile"), "--no-first-run", "--no-default-browser-check", "--window-size=480,820")
			if e = c.Start(); e != nil {
				return e
			}
			go c.Wait()
			return nil
		}
	}
	return errors.New("Microsoft Edge runtime not found")
}

// Allocate a real console without STARTF_USESTDHANDLES, so the CLI receives
// console input/output instead of the GUI parent's null standard handles.
func startLoginProcess(path string) (func() error, error) {
	app, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	line, err := syscall.UTF16PtrFromString(syscall.EscapeArg(path) + " auth login")
	if err != nil {
		return nil, err
	}
	var si syscall.StartupInfo
	si.Cb = uint32(unsafe.Sizeof(si))
	var pi syscall.ProcessInformation
	if err = syscall.CreateProcess(app, line, nil, nil, false, createNewConsole, nil, nil, &si, &pi); err != nil {
		return nil, err
	}
	syscall.CloseHandle(pi.Thread)
	return func() error {
		defer syscall.CloseHandle(pi.Process)
		if _, e := syscall.WaitForSingleObject(pi.Process, syscall.INFINITE); e != nil {
			return e
		}
		var code uint32
		if e := syscall.GetExitCodeProcess(pi.Process, &code); e != nil {
			return e
		}
		if code != 0 {
			return fmt.Errorf("CLI login exited with code %d", code)
		}
		return nil
	}, nil
}
