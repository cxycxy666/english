//go:build windows

package terminal

import (
	"syscall"
	"time"
)

var getAsyncKeyState = syscall.NewLazyDLL("user32.dll").NewProc("GetAsyncKeyState")

func spaceHoldSupported() bool {
	return true
}

func waitSpaceRelease() {
	const vkSpace = 0x20
	for {
		state, _, _ := getAsyncKeyState.Call(vkSpace)
		if state&0x8000 == 0 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
}
