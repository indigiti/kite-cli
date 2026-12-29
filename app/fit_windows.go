//go:build windows

package main

import (
	"errors"
	"fmt"
	"time"
	"unsafe"
)

// Edge fallback: use the exact instance title, never an arbitrary foreground window.
func fitWindow(title string) error {
	h := hwnd(title)
	if h == 0 {
		return errors.New("Trading window not found")
	}
	if v, _, _ := user32.NewProc("IsIconic").Call(h); v != 0 {
		return nil
	}
	if v, _, _ := user32.NewProc("IsZoomed").Call(h); v != 0 {
		return nil
	}
	mon, _, _ := user32.NewProc("MonitorFromWindow").Call(h, 2)
	if mon == 0 {
		return errors.New("Monitor unavailable")
	}
	info := struct {
		Size          uint32
		Monitor, Work windowRect
		Flags         uint32
	}{Size: 40}
	if ok, _, e := user32.NewProc("GetMonitorInfoW").Call(mon, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return fmt.Errorf("Monitor work area: %v", e)
	}
	var r windowRect
	if ok, _, e := user32.NewProc("GetWindowRect").Call(h, uintptr(unsafe.Pointer(&r))); ok == 0 {
		return fmt.Errorf("Window bounds: %v", e)
	}
	f := fitRect(r, info.Work)
	if f == r {
		return nil
	}
	if ok, _, e := user32.NewProc("SetWindowPos").Call(h, 0, uintptr(f.Left), uintptr(f.Top), uintptr(f.Right-f.Left), uintptr(f.Bottom-f.Top), 0x214); ok == 0 {
		return fmt.Errorf("Fit window: %v", e)
	}
	return nil
}
func enableDPI() {
	p := user32.NewProc("SetProcessDpiAwarenessContext")
	if p.Find() == nil {
		p.Call(^uintptr(3))
	}
}
func startupFit(title string, stop <-chan struct{}) {
	go func() {
		t := time.NewTicker(500 * time.Millisecond)
		defer t.Stop()
		deadline := time.After(20 * time.Second)
		for {
			select {
			case <-stop:
				return
			case <-deadline:
				return
			case <-t.C:
				if fitWindow(title) == nil {
					return
				}
			}
		}
	}()
}
