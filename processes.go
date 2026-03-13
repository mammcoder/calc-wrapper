//go:build windows

package main

import (
	"fmt"
	"strings"
	"unicode/utf16"
	"unsafe"
)

func normalizeName(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func utf16ToString(u []uint16) string {
	for i, v := range u {
		if v == 0 {
			u = u[:i]
			break
		}
	}
	return string(utf16.Decode(u))
}

func findProcessesByNames(names []string) ([]uint32, error) {
	h, _, err := procCreateToolhelp32.Call(uintptr(th32csSnapProcess), 0)
	if h == uintptr(^uintptr(0)) {
		return nil, fmt.Errorf("CreateToolhelp32Snapshot failed: %v", err)
	}
	defer procCloseHandle.Call(h)

	lookup := make(map[string]struct{}, len(names))
	for _, n := range names {
		lookup[normalizeName(n)] = struct{}{}
	}

	var entry processEntry32
	entry.dwSize = uint32(unsafe.Sizeof(entry))

	ret, _, err := procProcess32FirstW.Call(h, uintptr(unsafe.Pointer(&entry)))
	if ret == 0 {
		return nil, fmt.Errorf("Process32FirstW failed: %v", err)
	}

	pids := make([]uint32, 0, 4)
	for {
		name := normalizeName(utf16ToString(entry.szExeFile[:]))
		if _, ok := lookup[name]; ok {
			pids = append(pids, entry.th32ProcessID)
		}

		ret, _, _ = procProcess32NextW.Call(h, uintptr(unsafe.Pointer(&entry)))
		if ret == 0 {
			break
		}
	}
	return pids, nil
}
