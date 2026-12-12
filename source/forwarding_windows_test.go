package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Run the embedded script through the same PowerShell entry point. Only the
// network provider and undo store are replaced with isolated test fixtures.
const forwardingFixture = `
$fixture = $env:OPPO_FIXTURE
$fakeStore = [pscustomobject]@{}
$fakeStore | Add-Member ScriptMethod OpenSubKey { if (Test-Path "$fixture/record") { return $this } }
$fakeStore | Add-Member ScriptMethod CreateSubKey {
    if ($args[2] -ne [Microsoft.Win32.RegistryOptions]::Volatile) {throw 'incorrect registry lifetime'}
    if ($env:OPPO_FAULT -eq 'save') {throw 'save failed'}
    return $this
}
$fakeStore | Add-Member ScriptMethod GetValue { if ($args[0] -eq '11111111-1111-4111-8111-111111111111' -and (Test-Path "$fixture/record")) { return [IO.File]::ReadAllText("$fixture/record") } }
$fakeStore | Add-Member ScriptMethod SetValue { [IO.File]::WriteAllText("$fixture/record", $args[1]) }
$fakeStore | Add-Member ScriptMethod DeleteValue { [IO.File]::Delete("$fixture/record") }
$fakeStore | Add-Member ScriptMethod Dispose {}
function Get-NetAdapter {
    param([switch]$Physical)
    if (-not $Physical) {throw 'missing physical filter'}
    [pscustomobject]@{Name='无线 [1]'; InterfaceGuid='11111111-1111-4111-8111-111111111111'; ifIndex=11; HardwareInterface=$true; Virtual=$false; Status='Up'; InterfaceDescription='Wi-Fi test'}
    [pscustomobject]@{Name='TUN'; InterfaceGuid='22222222-2222-4222-8222-222222222222'; ifIndex=12; HardwareInterface=$false; Virtual=$true; Status='Up'}
}
function Get-NetIPInterface {
    param($AddressFamily, $PolicyStore)
    if ($AddressFamily -ne 'IPv4' -or $PolicyStore -ne 'ActiveStore') {throw 'unexpected read scope'}
    [pscustomobject]@{InterfaceIndex=11; InterfaceAlias='无线 [1]'; Forwarding=[IO.File]::ReadAllText("$fixture/state")}
    [pscustomobject]@{InterfaceIndex=12; InterfaceAlias='TUN'; Forwarding='Enabled'}
}
function Set-NetIPInterface {
    param($InterfaceIndex, $AddressFamily, $PolicyStore, $Forwarding, [switch]$Confirm)
    if ($InterfaceIndex -ne 11 -or $AddressFamily -ne 'IPv4' -or $PolicyStore -ne 'ActiveStore' -or $Confirm) {throw 'unexpected write scope'}
    [IO.File]::AppendAllText("$fixture/writes", $Forwarding + '/')
    if ($env:OPPO_FAULT -eq 'write') { throw 'write failed' }
    [IO.File]::WriteAllText("$fixture/state", $Forwarding)
    if ($env:OPPO_FAULT -eq 'partial') { throw 'provider returned an error after changing state' }
}
`

func TestForwardingWindowsProvider(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OPPO_FIXTURE", dir)
	t.Setenv("OPPO_FAULT", "")
	script := strings.Replace(forwardingScript, "[Microsoft.Win32.Registry]::LocalMachine", "$fakeStore", 1)
	if script == forwardingScript {
		t.Fatal("test store not installed")
	}
	script = forwardingFixture + script
	state := filepath.Join(dir, "state")
	setState := func(s string) {
		t.Helper()
		if err := os.WriteFile(state, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	invoke := func(action string, card forwardAdapter, wantError string) forwardAdapter {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		rows, err := runForwardingScript(ctx, forwardRequest{action, card}, script)
		if wantError != "" {
			if err == nil || !strings.Contains(err.Error(), wantError) {
				t.Fatalf("%s should fail with %s, got %v", action, wantError, err)
			}
			return forwardAdapter{}
		}
		if err != nil || len(rows) != 1 || rows[0].Name != "无线 [1]" {
			t.Fatalf("%s %v %v", action, rows, err)
		}
		return rows[0]
	}
	detect := func() forwardAdapter { return invoke("detect", forwardAdapter{}, "") }
	setState("Disabled")
	off := detect()
	if off.canRestore() || off.canDisable() {
		t.Fatal("originally disabled card became actionable")
	}
	invoke("restore", off, "没有匹配")
	setState("Enabled")
	card := detect()
	wrong := card
	wrong.ID = "22222222-2222-4222-8222-222222222222"
	invoke("disable", wrong, "网卡已变化")
	wrong = card
	wrong.Index++
	invoke("disable", wrong, "网卡已变化")
	setState("Disabled")
	invoke("disable", card, "状态或恢复记录已变化")
	setState("Enabled")
	t.Setenv("OPPO_FAULT", "save")
	invoke("disable", card, "save failed")
	if _, err := os.Stat(filepath.Join(dir, "writes")); !os.IsNotExist(err) {
		t.Fatal("write attempted before backup or after failed preflight")
	}
	t.Setenv("OPPO_FAULT", "write")
	invoke("disable", card, "write failed")
	if _, err := os.Stat(filepath.Join(dir, "record")); !os.IsNotExist(err) {
		t.Fatal("failed change left a stale undo")
	}
	t.Setenv("OPPO_FAULT", "partial")
	disabled := invoke("disable", card, "")
	t.Setenv("OPPO_FAULT", "")
	if !disabled.canRestore() || disabled != detect() {
		t.Fatal("record lost across processes")
	}
	invoke("disable", card, "状态或恢复记录已变化")
	wrong = disabled
	wrong.Record = "Enabled:22222222-2222-4222-8222-222222222222"
	invoke("restore", wrong, "状态或恢复记录已变化")
	t.Setenv("OPPO_FAULT", "write")
	invoke("restore", disabled, "write failed")
	if disabled != detect() {
		t.Fatal("failed restore lost recovery record")
	}
	t.Setenv("OPPO_FAULT", "")
	restored := invoke("restore", disabled, "")
	if restored != card || detect() != card {
		t.Fatal("failed to restore original state")
	}
	writes, err := os.ReadFile(filepath.Join(dir, "writes"))
	if err != nil || string(writes) != "Disabled/Disabled/Enabled/Enabled/" {
		t.Fatalf("unexpected writes %q %v", writes, err)
	}
}

func TestForwardingUIConfirmationAndRestore(t *testing.T) {
	preventLiveDiscovery(t)
	previous, previousConfirm := forwardRunner, forwardConfirm
	defer func() { forwardRunner, forwardConfirm = previous, previousConfirm }()
	runOnGUIThread(func() {
		h := createMainWindow()
		defer destroyWindow.Call(h)
		card := forwardAdapter{ID: "11111111-1111-4111-8111-111111111111", Name: "WLAN", Index: 11, Description: "Wi-Fi", Up: true, State: "Enabled"}
		yesToChange := false
		var confirmations int
		forwardConfirm = func(_ uintptr, _ string, body string, style uintptr) bool {
			confirmations++
			if !strings.Contains(body, "WLAN") || !strings.Contains(body, "→") || style&0x100 == 0 {
				t.Error("unsafe confirmation", body)
			}
			return yesToChange
		}
		forwardRunner = func(_ context.Context, req forwardRequest) ([]forwardAdapter, error) {
			switch req.Action {
			case "disable":
				card.State = "Disabled"
				card.Record = "Enabled:" + card.ID
			case "restore":
				card.State = "Enabled"
				card.Record = ""
			}
			return []forwardAdapter{card}, nil
		}
		wait := func() {
			t.Helper()
			job := activeForward
			if job == nil {
				t.Fatal("no active job")
			}
			until := time.Now().Add(3 * time.Second)
			for len(job.result) == 0 && time.Now().Before(until) {
				time.Sleep(time.Millisecond)
			}
			finishForward(job.token + 1)
			if activeForward == nil {
				t.Fatal("stale completion accepted")
			}
			mainProc(h, wmForwardDone, job.token, nil)
			if activeForward != nil {
				t.Fatal("job still active")
			}
		}
		if currentMode != modeNone || visibleStyleForTest(forwardChoice) {
			t.Fatal("unexpected startup selection")
		}
		mainCommand(chooseForwardMode)
		if activeForward != nil || !visibleStyleForTest(forwardChoice) || visibleStyleForTest(dllText) || visibleStyleForTest(yamlText) {
			t.Fatal("mode not independent")
		}
		mainCommand(detectForwardID)
		wait()
		if selectedPathIndex(forwardChoice) != -1 || enabledForTest(disableButton) || enabledForTest(restoreForwardButton) {
			t.Fatal("unselected adapter actionable")
		}
		sendMessage.Call(forwardChoice, 0x0100, 0x28, 0)
		if !enabledForTest(disableButton) || enabledForTest(restoreForwardButton) {
			t.Fatal("selection failed")
		}
		saveWindowForTest(t, h, "ui-forward.png")
		mainCommand(disableForwardID)
		if activeForward != nil || confirmations != 1 {
			t.Fatal("cancelled disable")
		}
		yesToChange = true
		mainCommand(disableForwardID)
		mainCommand(chooseDLLMode)
		if currentMode != modeForward || enabledForTest(disableButton) {
			t.Fatal("left an active write")
		}
		wait()
		if !enabledForTest(restoreForwardButton) || enabledForTest(disableButton) {
			t.Fatal("restore not offered")
		}
		yesToChange = false
		mainCommand(restoreForwardID)
		if activeForward != nil || confirmations != 3 {
			t.Fatal("cancelled restore")
		}
		yesToChange = true
		mainCommand(restoreForwardID)
		wait()
		if !enabledForTest(disableButton) || enabledForTest(restoreForwardButton) || confirmations != 4 {
			t.Fatal("restore did not reset controls")
		}
		mainCommand(chooseYAMLMode)
		mainCommand(disableForwardID)
		if activeForward != nil || visibleStyleForTest(forwardChoice) {
			t.Fatal("inactive mode command")
		}
	})
}
