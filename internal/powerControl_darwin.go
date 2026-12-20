//go:build darwin

package internal

/*
#cgo LDFLAGS: -framework IOKit -framework CoreFoundation

#include <IOKit/pwr_mgt/IOPMLib.h>

static IOReturn preventIdleSleep(IOPMAssertionID *id) {
	return IOPMAssertionCreateWithName(
		kIOPMAssertPreventUserIdleSystemSleep,
		kIOPMAssertionLevelOn,
		CFSTR("GoHFS active connection"),
		id
	);
}
*/
import "C"

import (
	"fmt"
	"time"
)

func GetPowerControl() *PowerControl {
	return &PowerControl{acquire: preventIdleSleep, idleDelay: 5 * time.Second}
}

func preventIdleSleep() (func() error, error) {
	var id C.IOPMAssertionID
	if result := C.preventIdleSleep(&id); result != C.kIOReturnSuccess {
		return nil, fmt.Errorf("create power assertion: IOKit error 0x%x", uint32(result))
	}
	return func() error {
		if result := C.IOPMAssertionRelease(id); result != C.kIOReturnSuccess {
			return fmt.Errorf("release power assertion: IOKit error 0x%x", uint32(result))
		}
		return nil
	}, nil
}
