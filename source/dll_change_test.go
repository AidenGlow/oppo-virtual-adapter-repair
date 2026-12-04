package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func dllOverwriteFixture(t *testing.T, restore bool) (*dllChangePlan, []byte, []byte) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "daemon")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	a, b := filepath.Join(dir, "wintun.dll"), filepath.Join(dir, suffix)
	if restore {
		a, b = b, a
	}
	source, target := testDLLImage(), append(testDLLImage(), []byte("previous-version")...)
	if err := os.WriteFile(a, source, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, target, 0600); err != nil {
		t.Fatal(err)
	}
	plan, err := prepareDLLChange(a, restore)
	if err != nil {
		t.Fatal(err)
	}
	return plan, source, target
}
func assertDLLBytes(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("file mismatch %s: %v", path, err)
	}
}
func TestDLLOverwriteRepairAndRestore(t *testing.T) {
	for _, restore := range []bool{false, true} {
		name := "repair"
		if restore {
			name = "restore"
		}
		t.Run(name, func(t *testing.T) {
			p, source, _ := dllOverwriteFixture(t, restore)
			result, err := applyDLLChange(p, true)
			if err != nil || result != p.target {
				t.Fatalf("%s %v", result, err)
			}
			assertDLLBytes(t, result, source)
			assertOnlyDLL(t, result)
			if _, err := os.Stat(p.source); !os.IsNotExist(err) {
				t.Fatal("source was not renamed", err)
			}
			// The usual reverse operation must still restore the renamed file.
			reverse, err := changeDLL(result, !restore)
			if err != nil {
				t.Fatal(err)
			}
			assertDLLBytes(t, reverse, source)
			assertOnlyDLL(t, reverse)
		})
	}
}
func TestDLLOverwriteRequiresConsent(t *testing.T) {
	p, source, target := dllOverwriteFixture(t, false)
	if _, err := applyDLLChange(p, false); err == nil {
		t.Fatal("missing consent accepted")
	}
	assertDLLBytes(t, p.source, source)
	assertDLLBytes(t, p.target, target)
	entries, _ := os.ReadDir(filepath.Dir(p.source))
	if len(entries) != 2 {
		t.Fatal("unexpected side effects")
	}
}
func TestDLLOverwriteRejectsStaleConfirmation(t *testing.T) {
	for _, which := range []string{"source", "target", "new-target"} {
		t.Run(which, func(t *testing.T) {
			p, source, target := dllOverwriteFixture(t, false)
			changed := append(testDLLImage(), []byte("changed-after-confirmation")...)
			if which == "source" {
				if err := os.WriteFile(p.source, changed, 0600); err != nil {
					t.Fatal(err)
				}
				source = changed
			} else if which == "target" {
				if err := os.WriteFile(p.target, changed, 0600); err != nil {
					t.Fatal(err)
				}
				target = changed
			} else {
				// Confirmation did not include an existing target.
				p.targetInfo = nil
				p.targetData = nil
			}
			if _, err := applyDLLChange(p, true); err == nil {
				t.Fatal("stale confirmation accepted")
			}
			assertDLLBytes(t, p.source, source)
			assertDLLBytes(t, p.target, target)
		})
	}
}
func TestDLLOverwriteRejectsNonFileTarget(t *testing.T) {
	p, source, _ := dllOverwriteFixture(t, false)
	if err := os.Remove(p.target); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(p.target, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := prepareDLLChange(p.source, false); err == nil {
		t.Fatal("directory target accepted")
	}
	assertDLLBytes(t, p.source, source)
}
func assertOnlyDLL(t *testing.T, path string) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 || entries[0].Name() != filepath.Base(path) {
		t.Fatalf("unexpected directory contents after overwrite: %v, %v", entries, err)
	}
}
