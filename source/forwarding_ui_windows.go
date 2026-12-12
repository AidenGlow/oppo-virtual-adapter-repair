package main

import (
	"context"
	"fmt"
	"time"
)

const (
	forwardChoiceID  = 701
	detectForwardID  = 702
	disableForwardID = 703
	restoreForwardID = 704
	wmForwardDone    = 0x8005
)

type forwardResult struct {
	cards []forwardAdapter
	err   error
}

type forwardJob struct {
	token   uintptr
	request forwardRequest
	cancel  context.CancelFunc
	result  chan forwardResult
}

var (
	forwardChoice, forwardSummary, detectButton, disableButton, restoreForwardButton uintptr
	forwardCards                                                                     []forwardAdapter
	activeForward                                                                    *forwardJob
	forwardSequence                                                                  uintptr
	forwardRunner                                                                    = runForwarding
	forwardConfirm                                                                   = alertFor
)

func addForwardControls() {
	add := mainView.add
	add("STATIC", "检查 IPv4 转发状态", 32, 114, -32, 28, 0, 0, fontSection, modeForward, "")
	add("STATIC", "如果选对网卡后开启 TUN 仍然断网，可以先检测，再决定是否临时关闭转发。", 32, 145, -32, 20, 0, 0, 1, modeForward, "")
	add("STATIC", "当前联网的 Wi-Fi 或以太网", 32, 172, -32, 20, 0, 0, 1, modeForward, "")
	forwardChoice = add("COMBOBOX", "", 32, 196, -32, 32, 3|0x10|0x200|0x00200000|wTab, forwardChoiceID, 0, modeForward, "forwardChoice")
	forwardSummary = add("STATIC", "", 32, 240, -32, 26, 0, 0, 0, modeForward, "")
	add("STATIC", "临时关闭 IPv4 转发可能影响电脑热点、网络共享和部分虚拟机。\r\n如遇问题可点击恢复。重启 Windows 后请重新检测。", 70, 281, -44, 40, 0, 0, 1, modeForward, "notice")
	detectButton = add("BUTTON", "检测转发状态", 32, 340, 148, 36, bsOwnerDraw|wTab, detectForwardID, 0, modeForward, "")
	disableButton = add("BUTTON", "临时关闭转发", 192, 340, 148, 36, bsOwnerDraw|wTab, disableForwardID, 0, modeForward, "")
	restoreForwardButton = add("BUTTON", "恢复原始设置", 352, 340, 148, 36, bsOwnerDraw|wTab, restoreForwardID, 0, modeForward, "")
	skinControl(forwardChoice, skinCombo)
}

func selectedForwardAdapter() forwardAdapter {
	i := selectedPathIndex(forwardChoice)
	if i < 0 || i >= len(forwardCards) {
		return forwardAdapter{}
	}
	return forwardCards[i]
}

var forwardPrimary uint32 = detectForwardID

func updateForwardControls() {
	card := selectedForwardAdapter()
	ready := currentMode == modeForward && activeForward == nil
	previous := forwardPrimary
	forwardPrimary = detectForwardID
	if card.canDisable() {
		forwardPrimary = disableForwardID
	} else if card.canRestore() {
		forwardPrimary = restoreForwardID
	}
	if previous != forwardPrimary {
		for _, h := range []uintptr{detectButton, disableButton, restoreForwardButton} {
			invalidateRectProc.Call(h, 0, 0)
		}
	}
	enable(forwardChoice, ready && len(forwardCards) > 0)
	enable(detectButton, ready)
	enable(disableButton, ready && card.canDisable())
	enable(restoreForwardButton, ready && card.canRestore())
	summary := "请先检测，再选择网卡。"
	switch {
	case activeForward != nil:
		summary = "正在读取并核对网卡状态…"
	case card.canRestore():
		summary = "IPv4 转发已关闭 · 可恢复为原来的开启状态。"
	case card.canDisable():
		summary = "IPv4 转发已开启 · 仅凭这一项无法确定断网原因。"
	case card.State == "Disabled":
		summary = "IPv4 转发已关闭 · 无需修改，未找到可用的恢复记录。"
	case card.ID != "":
		summary = "网卡未连接，请连接后重新检测。"
	case len(forwardCards) > 0:
		summary = "选择网卡即可查看本次检测结果。"
	}
	text(forwardSummary, summary)
}

func forwardWriting() bool {
	return activeForward != nil && activeForward.request.Action != "detect"
}

func stopForwardCheck() {
	if activeForward != nil {
		activeForward.cancel()
		activeForward = nil
	}
	forwardCards = nil
}

func beginForward(action string) {
	if currentMode != modeForward || activeForward != nil {
		return
	}
	card := selectedForwardAdapter()
	if action != "detect" {
		var title, change string
		switch {
		case action == "disable" && card.canDisable():
			title = "确认临时关闭 IPv4 转发"
			change = "已开启 → 已关闭\n\n可能影响移动热点、网络共享或虚拟机联网。正在给其他设备共享网络时，建议取消。"
		case action == "restore" && card.canRestore():
			title = "确认恢复 IPv4 转发"
			change = "已关闭 → 已开启（本工具记录的原始状态）\n\n恢复后 TUN 断网问题可能再次出现。"
		default:
			return
		}
		body := fmt.Sprintf("网卡：%s（接口 %d）\n设备：%s\nIPv4 转发：%s\n\n仅修改当前运行状态，重启后由 Windows 重新加载设置。是否继续？", card.Name, card.Index, card.Description, change)
		if !forwardConfirm(win, title, body, yesNo|warning|0x100) {
			text(statusText, "已取消，未更改网卡设置。")
			return
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	forwardSequence++
	job := &forwardJob{forwardSequence, forwardRequest{action, card}, cancel, make(chan forwardResult, 1)}
	activeForward = job
	updateForwardControls()
	if action == "detect" {
		text(statusText, "正在只读检测物理网卡的 IPv4 转发状态…")
	} else {
		text(statusText, "正在核对所选网卡、应用设置并回读结果，请稍候。")
	}
	owner, run := win, forwardRunner
	go func() {
		cards, err := run(ctx, job.request)
		job.result <- forwardResult{cards, err}
		postMessageProc.Call(owner, wmForwardDone, job.token, 0)
	}()
}

func finishForward(token uintptr) {
	job := activeForward
	if currentMode != modeForward || job == nil || job.token != token {
		return
	}
	var result forwardResult
	select {
	case result = <-job.result:
	default:
		return
	}
	job.cancel()
	activeForward = nil
	defer updateForwardControls()
	if result.err != nil {
		forwardCards = nil
		fillPathChoices(forwardChoice, "请重新检测", nil)
		text(statusText, "未能确认网卡状态，请重新检测。\r\n"+result.err.Error())
		return
	}
	if job.request.Action == "detect" {
		forwardCards = result.cards
		if len(forwardCards) == 0 {
			text(statusText, "未找到可用的物理网卡，请连接 Wi-Fi 或网线后重新检测。")
		} else {
			text(statusText, "检测完成。请核对网卡名称和设备说明，确认后才会修改。")
		}
	} else {
		for i, c := range forwardCards {
			if c.ID == job.request.ID {
				forwardCards[i] = result.cards[0]
			}
		}
		if job.request.Action == "disable" {
			text(statusText, job.request.Name+" 的 IPv4 转发已临时关闭。请测试 TUN 联网和手机连接。\r\n如共享网络受影响，请点击“恢复原始设置”。")
		} else {
			text(statusText, job.request.Name+" 的 IPv4 转发已恢复为开启。")
		}
	}
	labels := make([]string, len(forwardCards))
	selection := 0
	for i, c := range forwardCards {
		state := "已关闭"
		if c.State == "Enabled" {
			state = "已开启"
		}
		if c.canRestore() {
			state = "可恢复"
		}
		if !c.Up {
			state += " · 未连接"
		}
		labels[i] = fmt.Sprintf("%s · %s · %s", c.Name, state, c.Description)
		if c.ID == job.request.ID {
			selection = i + 1
		}
	}
	fillComboChoices(forwardChoice, "请选择联网网卡", labels)
	sendMessage.Call(forwardChoice, comboSetSelection, uintptr(selection), 0)
}
