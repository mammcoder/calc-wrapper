//go:build windows

package main

import (
	"bytes"
	"os/exec"
	"syscall"
	"time"
)

func startCalc() error {
	cmd := exec.Command("cmd", "/C", "start", "", "calc.exe")
	cmd.Stdout = &bytes.Buffer{}
	cmd.Stderr = &bytes.Buffer{}
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Start(); err != nil {
		return err
	}

	// Команда запускается асинхронно, поэтому освобождаем дескриптор процесса.
	return cmd.Process.Release()
}

func isCandidateCalculatorWindow(window windowInfo) bool {
	// У некоторых окон (например, промежуточных UWP) заголовок может быть пустым.
	if window.title == "" {
		return true
	}
	return isLikelyCalculatorWindow(window.title)
}

func listCalculatorWindows() ([]windowInfo, error) {
	pids, err := findProcessesByNames(calculatorProcessNames)
	if err != nil {
		return nil, err
	}

	windows := make([]windowInfo, 0, len(pids))
	for _, pid := range pids {
		for _, window := range getWindowsByPID(pid) {
			if !isCandidateCalculatorWindow(window) {
				continue
			}
			windows = append(windows, window)
		}
	}
	return windows, nil
}

func activateExistingCalculator() bool {
	windows, err := listCalculatorWindows()
	if err != nil {
		return false
	}

	for _, window := range windows {
		if bringWindowToFront(window.hwnd) {
			return true
		}
	}
	return false
}

func waitForCalculatorActivation(timeout, interval time.Duration) bool {
	deadline := time.Now().Add(timeout)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for time.Now().Before(deadline) {
		<-ticker.C
		if activateExistingCalculator() {
			return true
		}
	}

	return false
}

func main() {
	if activateExistingCalculator() {
		return
	}

	if err := startCalc(); err != nil {
		return
	}
	waitForCalculatorActivation(activationTimeout, activationInterval)
}
