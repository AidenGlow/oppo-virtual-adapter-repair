//go:build windows

package main

import (
	"os"
	"syscall"
	"testing"
)

func TestDLLOverwriteLockedFilesPreserveContent(t *testing.T) {
	for _, which := range []string{"source", "target"} {
		t.Run(which, func(t *testing.T) {
			p, source, target := dllOverwriteFixture(t, false)
			locked := p.source
			if which == "target" {
				locked = p.target
			}
			handle, err := syscall.CreateFile(nativePath(locked), syscall.GENERIC_READ, syscall.FILE_SHARE_READ, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
			if err != nil {
				t.Fatal(err)
			}
			defer syscall.CloseHandle(handle)
			_, err = applyDLLChange(p, true)
			if err == nil {
				t.Fatal("locked file overwritten")
			}
			assertDLLBytes(t, p.source, source)
			assertDLLBytes(t, p.target, target)
		})
	}
}
func TestDLLOverwriteReadOnlyTargetDoesNotReplace(t *testing.T) {
	p, source, target := dllOverwriteFixture(t, false)
	if err := os.Chmod(p.target, 0400); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(p.target, 0600)
	if _, err := applyDLLChange(p, true); err == nil {
		t.Fatal("read-only target overwritten")
	}
	assertDLLBytes(t, p.source, source)
	assertDLLBytes(t, p.target, target)
}
