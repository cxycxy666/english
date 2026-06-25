//go:build !windows

package terminal

func spaceHoldSupported() bool {
	return false
}

func waitSpaceRelease() {}
