//go:build windows

package main

import (
	"strings"
	"testing"
	"time"
	"unsafe"
)

func TestFluentHomeAndTheme(t *testing.T) {
	preventLiveDiscovery(t)
	runOnGUIThread(func() {
		old := ui
		defer func() { ui = old }()
		ui = &lightPalette
		h := createMainWindow()
		defer destroyWindow.Call(h)
		if currentMode != modeNone || visibleStyleForTest(statusText) || activePathSearch != nil || activeForward != nil {
			t.Fatal("首页误触发检测或显示了执行结果")
		}
		for _, name := range []string{"light", "dark"} {
			saveWindowForTest(t, h, "ui-home-"+name+".png")
			shot := windowImageForTest(t, h)
			pixel := shot.NRGBAAt(int(scale(30, mainView.dpi)), int(scale(185, mainView.dpi)))
			if uintptr(pixel.R)|uintptr(pixel.G)<<8|uintptr(pixel.B)<<16 != ui.surface {
				t.Fatal("卡片未按主题更新", name, pixel)
			}
			sendMessage.Call(h, wmCommand, themeID, 0)
		}
		for _, dpi := range []int32{96, 120, 144, 192} {
			for _, width := range []int32{600, 680, 1200} {
				r := nativeRect{0, 0, scale(width, dpi), scale(600, dpi)}
				handleDPI(&mainView, uintptr(dpi)|uintptr(dpi)<<16, unsafe.Pointer(&r))
				// Windows 可能按显示器的实际 DPI 限制最小宽度。子控件坐标属于实际客户区。
				var client nativeRect
				if ok, _, _ := getClientRectProc.Call(h, uintptr(unsafe.Pointer(&client))); ok == 0 || client.Right <= 0 || client.Bottom <= 0 {
					t.Fatal("无法取得实际客户区", dpi, width)
				}
				last := scale(130, dpi)
				n := 0
				for _, c := range mainView.controls {
					if modeIndex(c.key) < 0 {
						continue
					}
					var b nativeRect
					u32.NewProc("GetWindowRect").Call(c.hwnd, uintptr(unsafe.Pointer(&b)))
					u32.NewProc("MapWindowPoints").Call(0, h, uintptr(unsafe.Pointer(&b)), 2)
					if !visibleStyleForTest(c.hwnd) || b.Top < last || b.Left < 0 || b.Right > client.Right || b.Bottom > client.Bottom {
						t.Fatal("首页入口被遮挡", dpi, width, b, client)
					}
					n++
					last = b.Bottom
				}
				if n != 3 {
					t.Fatal("修复入口数量错误")
				}
			}
		}
		r := nativeRect{0, 0, 1020, 786}
		handleDPI(&mainView, 144|144<<16, unsafe.Pointer(&r))
		saveWindowForTest(t, h, "ui-home-150.png")
		sendMessage.Call(h, wmCommand, chooseDLLMode, 0)
		useManualDLL("C:\\OPPO\\daemon\\wintun.dll")
		sendMessage.Call(checkBox, 0x00f5, 0, 0)
		sendMessage.Call(h, wmCommand, themeID, 0)
		if ui != &darkPalette || !enabledForTest(renameButton) || currentMode != modeDLL {
			t.Fatal("切换主题改变了操作或勾选状态")
		}
		saveWindowForTest(t, h, "ui-dll-dark.png")
		sendMessage.Call(h, wmCommand, homeID, 0)
		if currentMode != modeNone || visibleStyleForTest(statusText) || enabledForTest(renameButton) {
			t.Fatal("返回首页仍允许修改")
		}
		sendMessage.Call(h, wmCommand, chooseDLLMode, 0)
		if enabledForTest(renameButton) {
			t.Fatal("保留了上次连接确认")
		}
		sendMessage.Call(h, wmCommand, chooseYAMLMode, 0)
		useManualProxy("C:\\Profiles\\merge.yaml")
		saveWindowForTest(t, h, "ui-yaml-dark.png")
		text(statusText, strings.Repeat("第一行内容\r\n", 15))
		scrollVisible := func() bool {
			style, _, _ := u32.NewProc("GetWindowLongPtrW").Call(statusText, ^uintptr(15))
			return style&wScroll != 0
		}
		if !scrollVisible() {
			t.Fatal("长结果缺少滚动条")
		}
		text(statusText, "短结果")
		if scrollVisible() {
			t.Fatal("短结果出现多余滚动条")
		}
		c := createChooserWindow()
		defer destroyWindow.Call(c)
		allAdapters = markRecommendedAdapters([]Adapter{{Name: "WLAN", HardwareKnown: true, Hardware: true, Status: "Up", HasRoute: true, RouteKnown: true, Gateway: "192.168.1.1"}, {Name: "以太网", HardwareKnown: true, Hardware: true, Status: "Up"}})
		fillNICList()
		sendMessage.Call(nicList, 0x0200, 0, uintptr(scale(60, chooserView.dpi))<<16|20)
		if hotRow != 1 || selected() != -1 || enabledForTest(nicConfirmButton) {
			t.Fatal("悬停不应选中网卡", hotRow)
		}
		sendMessage.Call(nicList, 0x02a3, 0, 0)
		if hotRow != -1 {
			t.Fatal("悬停反馈未清除")
		}
		sendMessage.Call(nicList, 0x0186, 0, 0)
		nicDetails()
		saveWindowForTest(t, c, "ui-chooser-dark.png")
		sendMessage.Call(c, wmCommand, themeID, 0)
		if ui != &lightPalette || selected() != 0 || !enabledForTest(nicConfirmButton) {
			t.Fatal("从网卡窗口切换主题改变了已选项")
		}
		saveWindowForTest(t, c, "ui-chooser-light.png")
	})
}

func TestFluentResizeAndResources(t *testing.T) {
	preventLiveDiscovery(t)
	runOnGUIThread(func() {
		old := ui
		defer func() { ui = old }()
		h := createMainWindow()
		defer destroyWindow.Call(h)
		mainCommand(chooseForwardMode)
		outside := int32(-20000)
		u32.NewProc("SetWindowPos").Call(h, 0, uintptr(int64(outside)), uintptr(int64(outside)), 0, 0, 0x15)
		showWindow.Call(h, 4)
		active := forwardChoice
		count := func() uintptr {
			r, _, _ := u32.NewProc("GetGuiResources").Call(^uintptr(0), 0)
			if r == 0 {
				t.Fatal("无法读取 GDI 计数")
			}
			return r
		}
		for i := 0; i < 4; i++ {
			toggleTheme()
		}
		before := count()
		const rounds = 60
		var elapsed time.Duration
		for i := 0; i < rounds; i++ {
			moveWindowProc.Call(h, uintptr(int64(outside)), uintptr(int64(outside)), uintptr(scale(620+int32(i%6)*30, mainView.dpi)), uintptr(scale(390+int32(i%4)*60, mainView.dpi)), 1)
			sendMessage.Call(h, wmVScroll, uintptr(i%2), 0)
			start := time.Now()
			sendMessage.Call(h, wmCommand, themeID, 0)
			elapsed += time.Since(start)
		}
		after := count()
		t.Logf("%d 次缩放、滚动和明暗切换，GDI %d → %d，主题消息和同步重绘平均 %s", rounds, before, after, elapsed/rounds)
		if after > before+4 || active != forwardChoice || currentMode != modeForward || activeForward != nil {
			t.Fatal("资源增长或主题切换重新创建了控件")
		}
	})
}
