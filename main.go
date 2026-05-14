//go:build windows

package main

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32                   = windows.NewLazySystemDLL("user32.dll")
	dwmapi                   = windows.NewLazySystemDLL("dwmapi.dll")
	procSetProcessDPIAware   = user32.NewProc("SetProcessDPIAware")
	procGetCursorPos         = user32.NewProc("GetCursorPos")
	procMonitorFromPoint     = user32.NewProc("MonitorFromPoint")
	procMonitorFromWindow    = user32.NewProc("MonitorFromWindow")
	procGetMonitorInfoW      = user32.NewProc("GetMonitorInfoW")
	procEnumWindows          = user32.NewProc("EnumWindows")
	procIsWindowVisible      = user32.NewProc("IsWindowVisible")
	procIsIconic             = user32.NewProc("IsIconic")
	procGetWindow            = user32.NewProc("GetWindow")
	procGetWindowRect        = user32.NewProc("GetWindowRect")
	procSetWindowPos         = user32.NewProc("SetWindowPos")
	procGetWindowTextLengthW = user32.NewProc("GetWindowTextLengthW")
	procGetWindowLongPtrW    = user32.NewProc("GetWindowLongPtrW")
	procDwmGetWindowAttribute = dwmapi.NewProc("DwmGetWindowAttribute")
)

const (
	monitorDefaultToNearest = 2
	gwOwner                 = 4
	gwlExStyle              = ^uintptr(0) - 19 // -20 as uintptr
	wsExToolWindow          = 0x00000080
	wsExAppWindow           = 0x00040000
	swpNoZOrder             = 0x0004
	swpNoActivate           = 0x0010
	swpAsyncWindowPos       = 0x4000
	dwmwaCloaked            = 14
)

type point struct {
	X, Y int32
}

type rect struct {
	Left, Top, Right, Bottom int32
}

type monitorInfo struct {
	CbSize    uint32
	RcMonitor rect
	RcWork    rect
	DwFlags   uint32
}

func getCursorPos() (point, bool) {
	var p point
	r, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	return p, r != 0
}

func monitorFromPoint(p point) uintptr {
	// On amd64 the 8-byte POINT is passed packed into one register.
	packed := uint64(uint32(p.X)) | uint64(uint32(p.Y))<<32
	r, _, _ := procMonitorFromPoint.Call(uintptr(packed), monitorDefaultToNearest)
	return r
}

func monitorFromWindow(hwnd syscall.Handle) uintptr {
	r, _, _ := procMonitorFromWindow.Call(uintptr(hwnd), monitorDefaultToNearest)
	return r
}

func getMonitorInfo(hMon uintptr) (monitorInfo, bool) {
	var mi monitorInfo
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	r, _, _ := procGetMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&mi)))
	return mi, r != 0
}

func isVisible(hwnd syscall.Handle) bool {
	r, _, _ := procIsWindowVisible.Call(uintptr(hwnd))
	return r != 0
}

func isIconic(hwnd syscall.Handle) bool {
	r, _, _ := procIsIconic.Call(uintptr(hwnd))
	return r != 0
}

func getOwner(hwnd syscall.Handle) syscall.Handle {
	r, _, _ := procGetWindow.Call(uintptr(hwnd), gwOwner)
	return syscall.Handle(r)
}

func getWindowRect(hwnd syscall.Handle) (rect, bool) {
	var r rect
	ok, _, _ := procGetWindowRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&r)))
	return r, ok != 0
}

func getTitleLen(hwnd syscall.Handle) int {
	r, _, _ := procGetWindowTextLengthW.Call(uintptr(hwnd))
	return int(r)
}

func getExStyle(hwnd syscall.Handle) uintptr {
	r, _, _ := procGetWindowLongPtrW.Call(uintptr(hwnd), gwlExStyle)
	return r
}

func isCloaked(hwnd syscall.Handle) bool {
	var cloaked uint32
	r, _, _ := procDwmGetWindowAttribute.Call(
		uintptr(hwnd),
		dwmwaCloaked,
		uintptr(unsafe.Pointer(&cloaked)),
		unsafe.Sizeof(cloaked),
	)
	if r != 0 {
		return false
	}
	return cloaked != 0
}

func shouldMove(hwnd syscall.Handle) bool {
	if !isVisible(hwnd) {
		return false
	}
	if isIconic(hwnd) {
		return false
	}
	if getOwner(hwnd) != 0 {
		return false
	}
	if getTitleLen(hwnd) == 0 {
		return false
	}
	ex := getExStyle(hwnd)
	if ex&wsExToolWindow != 0 && ex&wsExAppWindow == 0 {
		return false
	}
	if isCloaked(hwnd) {
		return false
	}
	return true
}

func moveToMonitor(hwnd syscall.Handle, dst monitorInfo) {
	srcMon := monitorFromWindow(hwnd)
	if srcMon == 0 {
		return
	}
	src, ok := getMonitorInfo(srcMon)
	if !ok {
		return
	}
	if src.RcMonitor == dst.RcMonitor {
		return
	}

	wr, ok := getWindowRect(hwnd)
	if !ok {
		return
	}
	w := wr.Right - wr.Left
	h := wr.Bottom - wr.Top

	relX := wr.Left - src.RcWork.Left
	relY := wr.Top - src.RcWork.Top
	newX := dst.RcWork.Left + relX
	newY := dst.RcWork.Top + relY

	dstW := dst.RcWork.Right - dst.RcWork.Left
	dstH := dst.RcWork.Bottom - dst.RcWork.Top
	if w > dstW {
		w = dstW
		newX = dst.RcWork.Left
	} else if newX+w > dst.RcWork.Right {
		newX = dst.RcWork.Right - w
	}
	if newX < dst.RcWork.Left {
		newX = dst.RcWork.Left
	}
	if h > dstH {
		h = dstH
		newY = dst.RcWork.Top
	} else if newY+h > dst.RcWork.Bottom {
		newY = dst.RcWork.Bottom - h
	}
	if newY < dst.RcWork.Top {
		newY = dst.RcWork.Top
	}

	procSetWindowPos.Call(
		uintptr(hwnd),
		0,
		uintptr(newX), uintptr(newY), uintptr(w), uintptr(h),
		swpNoZOrder|swpNoActivate|swpAsyncWindowPos,
	)
}

func main() {
	procSetProcessDPIAware.Call()

	cursor, ok := getCursorPos()
	if !ok {
		return
	}
	targetMon := monitorFromPoint(cursor)
	if targetMon == 0 {
		return
	}
	target, ok := getMonitorInfo(targetMon)
	if !ok {
		return
	}

	var targets []syscall.Handle
	cb := windows.NewCallback(func(hwnd syscall.Handle, _ uintptr) uintptr {
		if shouldMove(hwnd) {
			targets = append(targets, hwnd)
		}
		return 1
	})
	procEnumWindows.Call(cb, 0)

	for _, h := range targets {
		moveToMonitor(h, target)
	}
}
