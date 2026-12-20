//go:build windows

package internal

import (
	"errors"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	powerRequestContextSimpleString = 1
	powerRequestSystemRequired      = 1
)

type powerRequestReason struct {
	version            uint32
	flags              uint32
	simpleReasonString *uint16
	// Space for the rest of the Detailed member of the Win32 Reason union.
	_ [2]uint32
	_ uintptr
}

func GetPowerControl() *PowerControl {
	kernel32 := windows.NewLazySystemDLL("kernel32.dll")
	create := kernel32.NewProc("PowerCreateRequest")
	set := kernel32.NewProc("PowerSetRequest")
	clear := kernel32.NewProc("PowerClearRequest")
	return &PowerControl{acquire: func() (func() error, error) {
		for _, proc := range []*windows.LazyProc{create, set, clear} {
			if err := proc.Find(); err != nil {
				return nil, err
			}
		}
		reasonString, err := windows.UTF16PtrFromString("GoHFS active connection")
		if err != nil {
			return nil, err
		}
		reason := powerRequestReason{flags: powerRequestContextSimpleString, simpleReasonString: reasonString}
		handle, _, callErr := create.Call(uintptr(unsafe.Pointer(&reason)))
		if windows.Handle(handle) == windows.InvalidHandle {
			return nil, fmt.Errorf("PowerCreateRequest: %w", callErr)
		}
		if result, _, err := set.Call(handle, powerRequestSystemRequired); result == 0 {
			return nil, errors.Join(fmt.Errorf("PowerSetRequest: %w", err), windows.CloseHandle(windows.Handle(handle)))
		}
		return func() error {
			result, _, err := clear.Call(handle, powerRequestSystemRequired)
			closeErr := windows.CloseHandle(windows.Handle(handle))
			if result == 0 {
				return errors.Join(fmt.Errorf("PowerClearRequest: %w", err), closeErr)
			}
			return closeErr
		}, nil
	}}
}
