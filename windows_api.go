//go:build windows

package main

import (
	"syscall"
	"time"
)

var (
	kernel32               = syscall.NewLazyDLL("kernel32.dll")
	procCreateToolhelp32   = kernel32.NewProc("CreateToolhelp32Snapshot")
	procProcess32FirstW    = kernel32.NewProc("Process32FirstW")
	procProcess32NextW     = kernel32.NewProc("Process32NextW")
	procCloseHandle        = kernel32.NewProc("CloseHandle")
	procGetCurrentThreadID = kernel32.NewProc("GetCurrentThreadId")

	user32                     = syscall.NewLazyDLL("user32.dll")
	procEnumWindows            = user32.NewProc("EnumWindows")
	procGetWindowThreadPID     = user32.NewProc("GetWindowThreadProcessId")
	procIsWindowVisible        = user32.NewProc("IsWindowVisible")
	procSetForegroundWindow    = user32.NewProc("SetForegroundWindow")
	procShowWindowAsync        = user32.NewProc("ShowWindowAsync")
	procIsIconic               = user32.NewProc("IsIconic")
	procGetForegroundWindow    = user32.NewProc("GetForegroundWindow")
	procAttachThreadInput      = user32.NewProc("AttachThreadInput")
	procBringWindowToTop       = user32.NewProc("BringWindowToTop")
	procSetActiveWindow        = user32.NewProc("SetActiveWindow")
	procSetFocus               = user32.NewProc("SetFocus")
	procGetWindowTextLengthW   = user32.NewProc("GetWindowTextLengthW")
	procGetWindowTextW         = user32.NewProc("GetWindowTextW")
	procAllowSetForegroundWind = user32.NewProc("AllowSetForegroundWindow")
)

const (
	th32csSnapProcess = 0x00000002
	swShow            = 5
	swRestore         = 9
	asfwAny           = 0xFFFFFFFF
	foregroundRetries = 6

	foregroundRetryDelay = 120 * time.Millisecond
	activationTimeout    = 12 * time.Second
	activationInterval   = 200 * time.Millisecond
)

var calculatorTitleHints = []string{
	"calculator",
	"калькулятор",
}

var calculatorProcessNames = []string{
	"Calculator.exe",
	"CalculatorApp.exe",
	"ApplicationFrameHost.exe",
}

type processEntry32 struct {
	dwSize              uint32
	cntUsage            uint32
	th32ProcessID       uint32
	th32DefaultHeapID   uintptr
	th32ModuleID        uint32
	cntThreads          uint32
	th32ParentProcessID uint32
	pcPriClassBase      int32
	dwFlags             uint32
	szExeFile           [260]uint16
}

type windowInfo struct {
	hwnd  syscall.Handle
	title string
}

type enumCallback func(hwnd syscall.Handle, lparam uintptr) bool
