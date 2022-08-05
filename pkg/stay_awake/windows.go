//go:build windows

package stay_awake

// SPDX-License-Identifier: GPL-3.0-or-later

import (
	"errors"
	"fmt"
	"syscall"
)

// Source: https://docs.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-setthreadexecutionstate
const (
	// Informs the system that the state being set should remain in effect until
	// the next call that uses ES_CONTINUOUS and one of the other state flags is
	// cleared.
	ES_CONTINUOUS = 0x80000000

	//  Forces the system to be in the working state by resetting the system idle timer.
	ES_SYSTEM_REQUIRED = 0x00000001
)

// stayAwake tells the OS / Desktop environment to not go to sleep while this
// process is running.
func stayAwake() error {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	if kernel32 == nil {
		return errors.New("unable to load kernel32.dll")
	}

	setThreadExecStateProc := kernel32.NewProc("SetThreadExecutionState")
	if setThreadExecStateProc == nil {
		return errors.New("unable to find SetThreadExecutionState in kernel32.dll")
	}

	_, _, err := setThreadExecStateProc.Call(uintptr(ES_CONTINUOUS | ES_SYSTEM_REQUIRED))
	if err != nil {
		return fmt.Errorf("error calling SetThreadExecutionState from kernel32.dll: %w", err)
	}

	return nil
}
