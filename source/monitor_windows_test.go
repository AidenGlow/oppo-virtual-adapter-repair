//go:build windows

package main

import (
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

// 实际移动隐藏的原生窗口，Windows 自行发送 DPI 变化消息。
func TestWindowAcrossMonitors(t *testing.T) {
	preventLiveDiscovery(t)
	runOnGUIThread(func() {
		awareness := u32.NewProc("SetThreadDpiAwarenessContext")
		if awareness.Find() != nil {
			t.Skip("当前系统缺少每屏 DPI 支持")
		}
		before, _, _ := awareness.Call(^uintptr(3))
		if before == 0 {
			t.Skip("无法启用 PerMonitorV2")
		}
		defer awareness.Call(before)
		var screens []nativeRect
		enum := syscall.NewCallback(func(_ uintptr, _ uintptr, r *nativeRect, _ uintptr) uintptr {
			screens = append(screens, *r)
			return 1
		})
		u32.NewProc("EnumDisplayMonitors").Call(0, 0, enum, 0)
		t.Logf("显示器 %v", screens)
		if len(screens) < 2 {
			t.Skip("需要两块真实显示器")
		}
		h := createMainWindow()
		defer destroyWindow.Call(h)
		move := func(v *uiView, screen nativeRect) {
			x, y := screen.Left+32, screen.Top+32
			if ok, _, err := setPosProc.Call(v.hwnd, 0, uintptr(x), uintptr(y), 0, 0, 0x15); ok == 0 {
				t.Fatal(err)
			}
			var rect nativeRect
			u32.NewProc("GetWindowRect").Call(v.hwnd, uintptr(unsafe.Pointer(&rect)))
			dpi, _, _ := getDPIProc.Call(v.hwnd)
			if int32(dpi) != v.dpi || dpi == 0 || rect.Right <= rect.Left || rect.Bottom <= rect.Top {
				t.Fatalf("系统 DPI %d，窗口 DPI %d，边界 %v", dpi, v.dpi, rect)
			}
			if rect.Right <= screen.Left || rect.Left >= screen.Right || rect.Bottom <= screen.Top || rect.Top >= screen.Bottom {
				t.Fatal("窗口未到达目标显示器", rect, screen)
			}
			t.Logf("窗口 %d，位置 %v，DPI %d", v.hwnd, rect, dpi)
		}
		for _, mode := range []repairMode{modeNone, modeDLL, modeYAML, modeForward} {
			if mode != modeNone {
				setRepairMode(mode)
				stopPathSearch()
			}
			move(&mainView, screens[1])
			runtime.GC()
			move(&mainView, screens[0])
			if currentMode != mode || activeForward != nil || enabledForTest(renameButton) {
				t.Fatal("跨屏改变了当前修复方式或操作状态")
			}
		}
		c := createChooserWindow()
		move(&chooserView, screens[1])
		move(&chooserView, screens[0])
		destroyWindow.Call(c)
		b := createYAMLBackupWindow("")
		defer destroyWindow.Call(b)
		move(&backupView, screens[1])
		move(&backupView, screens[0])
	})
}
