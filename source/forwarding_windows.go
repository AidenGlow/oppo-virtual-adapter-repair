package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

//go:embed forwarding.ps1
var forwardingScript string

type forwardAdapter struct {
	ID, Name, Description string
	Index                 int
	Up                    bool
	State, Record         string
}

type forwardRequest struct {
	Action string
	forwardAdapter
}

func (a forwardAdapter) canDisable() bool {
	return a.Up && a.State == "Enabled"
}
func (a forwardAdapter) canRestore() bool {
	return a.State == "Disabled" && strings.HasPrefix(a.Record, "Enabled:") && len(a.Record) == 44
}

func runForwarding(ctx context.Context, request forwardRequest) ([]forwardAdapter, error) {
	return runForwardingScript(ctx, request, forwardingScript)
}

func runForwardingScript(ctx context.Context, request forwardRequest, script string) ([]forwardAdapter, error) {
	raw, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	exe := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	cmd := exec.CommandContext(ctx, exe, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Env = append(os.Environ(), "OPPO_FORWARD_REQUEST="+string(raw))
	data, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("操作超时或已取消，请重新检测当前状态。")
	}
	if err != nil {
		if detail := strings.TrimSpace(string(data)); detail != "" {
			return nil, fmt.Errorf("%s", detail)
		}
		return nil, fmt.Errorf("无法访问 Windows 网卡设置，请检查管理员授权和 PowerShell。%v", err)
	}
	var cards []forwardAdapter
	if json.Unmarshal(data, &cards) != nil {
		return nil, fmt.Errorf("无法解析网卡状态，请重新检测。")
	}
	if request.Action != "detect" {
		if len(cards) != 1 || cards[0].ID != request.ID || cards[0].Index != request.Index || cards[0].Name != request.Name {
			return nil, fmt.Errorf("无法核实修改后的网卡，请重新检测。")
		}
		if request.Action == "disable" && !cards[0].canRestore() || request.Action == "restore" && cards[0].State != "Enabled" {
			return nil, fmt.Errorf("无法确认转发状态，请重新检测。")
		}
	}
	return cards, nil
}
