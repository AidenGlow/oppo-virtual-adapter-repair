//go:build windows

package main

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestUIDLLOverwriteConfirmationWithoutBackup(t *testing.T) {
	preventLiveDiscovery(t)
	for _, restore := range []bool{false, true} {
		name := "repair"
		if restore {
			name = "restore-without-phone-checkbox"
		}
		t.Run(name, func(t *testing.T) {
			p, source, _ := dllOverwriteFixture(t, restore)
			before := backupDirectorySnapshotForTest(t, filepath.Dir(p.source))
			oldConfirm, oldFinish := confirmDLLChange, finishDLLChange
			defer func() { confirmDLLChange, finishDLLChange = oldConfirm, oldFinish }()
			confirmations, finishes := 0, 0
			accept := false
			confirmDLLChange = func(owner uintptr, title, body string, flags uintptr) bool {
				confirmations++
				for _, text := range []string{p.source, p.target, "目标文件已存在", "不保留旧副本", "直接覆盖"} {
					if !strings.Contains(body, text) {
						t.Fatalf("missing confirmation text %s", text)
					}
				}
				direction := "“" + filepath.Base(p.source) + "” 直接覆盖 “" + filepath.Base(p.target) + "”"
				if !strings.Contains(body, direction) || (!restore && !strings.Contains(body, "USB")) {
					t.Fatalf("missing operation-specific warning: %s", body)
				}
				return accept
			}
			finishDLLChange = func() { finishes++ }
			runOnGUIThread(func() {
				h := createMainWindow()
				defer destroyWindow.Call(h)
				setRepairMode(modeDLL)
				stopPathSearch()
				useManualDLL(p.source)
				sendMessage.Call(checkBox, 0x00f1, 0, 0)
				if !restore {
					sendMessage.Call(checkBox, 0x00f1, checked, 0)
				}
				renameAction(restore)
				if confirmations != 1 || finishes != 0 {
					t.Fatal("denial flow incorrect")
				}
				if after := backupDirectorySnapshotForTest(t, filepath.Dir(p.source)); !reflect.DeepEqual(before, after) {
					t.Fatal("cancel wrote files")
				}
				accept = true
				renameAction(restore)
				if confirmations != 2 || finishes != 1 {
					t.Fatal("confirmation did not execute")
				}
				assertDLLBytes(t, p.target, source)
				assertOnlyDLL(t, p.target)
			})
		})
	}
}
