//go:build windows

package main

import (
	"strings"
	"syscall"
	"time"
	"unsafe"
)

func getWindowText(hwnd syscall.Handle) string {
	n, _, _ := procGetWindowTextLengthW.Call(uintptr(hwnd))
	if n == 0 {
		return ""
	}

	buf := make([]uint16, n+1)
	procGetWindowTextW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return utf16ToString(buf)
}

func enumWindows(cb enumCallback, lparam uintptr) {
	fn := syscall.NewCallback(func(hwnd uintptr, l uintptr) uintptr {
		if cb(syscall.Handle(hwnd), l) {
			return 1
		}
		return 0
	})
	procEnumWindows.Call(fn, lparam)
}

func getWindowsByPID(pid uint32) []windowInfo {
	windows := make([]windowInfo, 0, 4)
	enumWindows(func(hwnd syscall.Handle, _ uintptr) bool {
		var outPID uint32
		procGetWindowThreadPID.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&outPID)))
		if outPID != pid {
			return true
		}

		visible, _, _ := procIsWindowVisible.Call(uintptr(hwnd))
		if visible == 0 {
			return true
		}

		windows = append(windows, windowInfo{
			hwnd:  hwnd,
			title: getWindowText(hwnd),
		})
		return true
	}, 0)
	return windows
}

func isLikelyCalculatorWindow(title string) bool {
	lower := strings.ToLower(title)
	for _, hint := range calculatorTitleHints {
		if strings.Contains(lower, hint) {
			return true
		}
	}
	return false
}

func getThreadIDByWindow(hwnd syscall.Handle) uint32 {
	tid, _, _ := procGetWindowThreadPID.Call(uintptr(hwnd), 0)
	return uint32(tid)
}

func withAttachedThreads(targetHWND syscall.Handle, fn func()) {
	currentTID, _, _ := procGetCurrentThreadID.Call()
	targetTID := uintptr(getThreadIDByWindow(targetHWND))

	foregroundHWND, _, _ := procGetForegroundWindow.Call()
	foregroundTID := uintptr(0)
	if foregroundHWND != 0 {
		foregroundTID = uintptr(getThreadIDByWindow(syscall.Handle(foregroundHWND)))
	}

	// Временно "склеиваем" очереди ввода потоков, иначе Windows может игнорировать
	// попытки перевести окно в foreground из другого потока.
	attachedToTarget := false
	if targetTID != 0 && targetTID != currentTID {
		r, _, _ := procAttachThreadInput.Call(currentTID, targetTID, 1)
		attachedToTarget = r != 0
	}
	defer func() {
		if attachedToTarget {
			procAttachThreadInput.Call(currentTID, targetTID, 0)
		}
	}()

	attachedToForeground := false
	if foregroundTID != 0 && foregroundTID != currentTID {
		r, _, _ := procAttachThreadInput.Call(currentTID, foregroundTID, 1)
		attachedToForeground = r != 0
	}
	defer func() {
		if attachedToForeground {
			procAttachThreadInput.Call(currentTID, foregroundTID, 0)
		}
	}()

	fn()
}

func setWindowForeground(hwnd syscall.Handle) {
	withAttachedThreads(hwnd, func() {
		procBringWindowToTop.Call(uintptr(hwnd))
		procSetActiveWindow.Call(uintptr(hwnd))
		procSetFocus.Call(uintptr(hwnd))
		procSetForegroundWindow.Call(uintptr(hwnd))
	})
}

func bringWindowToFront(hwnd syscall.Handle) bool {
	if hwnd == 0 {
		return false
	}

	// Разрешаем текущему процессу инициировать перевод окна в foreground.
	procAllowSetForegroundWind.Call(asfwAny)

	isIconic, _, _ := procIsIconic.Call(uintptr(hwnd))
	if isIconic != 0 {
		procShowWindowAsync.Call(uintptr(hwnd), swRestore)
	} else {
		procShowWindowAsync.Call(uintptr(hwnd), swShow)
	}

	for i := 0; i < foregroundRetries; i++ {
		setWindowForeground(hwnd)

		fg, _, _ := procGetForegroundWindow.Call()
		if syscall.Handle(fg) == hwnd {
			return true
		}
		time.Sleep(foregroundRetryDelay)
	}

	fg, _, _ := procGetForegroundWindow.Call()
	return syscall.Handle(fg) == hwnd
}
