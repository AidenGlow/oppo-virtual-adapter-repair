//go:build windows

package main

import (
	"runtime"
	"testing"
)

// 通过不同栈深度让系统回调落在 Go 扩栈边界，覆盖小整数 LPARAM 被
// 当成非法地址的问题。进程发生 fatal error 时普通 recover 无法捕获。
//
//go:noinline
func msgAtDepth(h uintptr, id uint32, w, l uintptr, n int) {
	var pad [5]uintptr
	if n == 0 {
		sendMessage.Call(h, uintptr(id), w, l)
	} else {
		msgAtDepth(h, id, w, l, n-1)
	}
	runtime.KeepAlive(&pad)
}
func TestScalarLPARAMDuringStackGrowth(t *testing.T) {
	runOnGUIThread(func() {
		h := createMainWindow()
		defer destroyWindow.Call(h)
		for _, a := range [][4]uintptr{
			{dllText, 0x153, ^uintptr(0), 35}, // CB_SETITEMHEIGHT，125% 下的选择框高度
			{dllText, 0x153, 0, 40},
			{dllText, 0x160, 850, 0},
			{h, 0x7f, 2, 120},
			{h, 0x84, 0, 100},
			{statusText, wmFont, mainView.fonts[1], 1},
			{checkBox, 0x200, 0, 4}, // WM_MOUSEMOVE，位置 (4, 0)
		} {
			for i := 0; i < 240; i++ {
				if i%16 == 0 {
					runtime.GC()
				}
				msgAtDepth(a[0], uint32(a[1]), a[2], a[3], i)
			}
		}
		height, _, _ := sendMessage.Call(dllText, 0x154, ^uintptr(0), 0)
		if height != 35 {
			t.Fatalf("选择框高度消息未正确传递，返回 %d", height)
		}
	})
}
