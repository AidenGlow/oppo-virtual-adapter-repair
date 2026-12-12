//go:build windows

package main

import (
	"runtime"
	"syscall"
	"unsafe"
)

const skinCombo = 1
const skinCheckbox = 2
const skinButton = 3
const skinList = 4
const skinText = 5

func batchListUpdates(h uintptr) func() {
	sendMessage.Call(h, 0x000b, 0, 0) // WM_SETREDRAW
	return func() {
		sendMessage.Call(h, 0x000b, 1, 0)
		invalidateRectProc.Call(h, 0, 1)
	}
}

// 原生只读文本框仅在内容溢出时显示滚动条。
func fitScrollBar(h uintptr) {
	var rect nativeRect
	sendMessage.Call(h, 0xb2, 0, uintptr(unsafe.Pointer(&rect))) // EM_GETRECT
	if rect.Bottom <= rect.Top {
		return
	}
	font, _, _ := sendMessage.Call(h, 0x31, 0, 0)
	if font == 0 {
		return
	}
	dc, _, _ := u32.NewProc("GetDC").Call(h)
	old, _, _ := selectObjectProc.Call(dc, font)
	var size point
	g32.NewProc("GetTextExtentPoint32W").Call(dc, uintptr(unsafe.Pointer(pstr("字"))), 1, uintptr(unsafe.Pointer(&size)))
	selectObjectProc.Call(dc, old)
	u32.NewProc("ReleaseDC").Call(h, dc)
	lines, _, _ := sendMessage.Call(h, 0xba, 0, 0) // EM_GETLINECOUNT
	need := int32(lines)*size.Y > rect.Bottom-rect.Top
	style, _, _ := u32.NewProc("GetWindowLongPtrW").Call(h, ^uintptr(15))
	if need != (style&wScroll != 0) {
		flag := uintptr(0)
		if need {
			flag = 1
		}
		u32.NewProc("ShowScrollBar").Call(h, 1, flag)
	}
}

var hotRow int32 = -1

func hoverRow(h uintptr, next int32) {
	if hotRow == next {
		return
	}
	for _, index := range [2]int32{hotRow, next} {
		if index < 0 {
			continue
		}
		var r nativeRect
		if ok, _, _ := sendMessage.Call(h, 0x0198, uintptr(index), uintptr(unsafe.Pointer(&r))); int32(ok) != -1 {
			invalidateRectProc.Call(h, uintptr(unsafe.Pointer(&r)), 0)
		}
	}
	hotRow = next
}

// 所有窗口在同一 GUI 线程，最多一个控件跟踪鼠标。
var hotControl uintptr

func isHot(d *drawItemData) bool { return hotControl == d.Window && d.State&4 == 0 }

var (
	subclassCallback uintptr
	comctl           = syscall.NewLazyDLL("comctl32.dll")
	setSubclass      = comctl.NewProc("SetWindowSubclass")
	defSubclass      = comctl.NewProc("DefSubclassProc")
	removeSubclass   = comctl.NewProc("RemoveWindowSubclass")
)

// 只接管绘制；选择、勾选、键盘和原生控件消息仍交给 Windows。
func skinControl(h uintptr, kind uintptr) {
	if subclassCallback == 0 {
		subclassCallback = syscall.NewCallback(skinProc)
	}
	if ok, _, err := setSubclass.Call(h, subclassCallback, kind, 0); ok == 0 {
		panic(err)
	}
}

func skinProc(h uintptr, m uint32, w, l, kind, ref uintptr) uintptr {
	if kind == skinText && m != 0x0082 {
		value, _, _ := defSubclass.Call(h, uintptr(m), w, l)
		if m == wmSize || m == wmFont || m == 0x000c {
			fitScrollBar(h)
		}
		return value
	}
	switch m {
	case 0x0200: // WM_MOUSEMOVE
		if hotControl != h {
			track := struct {
				Size, Flags uint32
				Window      uintptr
				Time        uint32
			}{Flags: 2, Window: h}
			track.Size = uint32(unsafe.Sizeof(track))
			if ok, _, _ := u32.NewProc("TrackMouseEvent").Call(uintptr(unsafe.Pointer(&track))); ok != 0 {
				old := hotControl
				hotControl = h
				hotRow = -1
				if old != 0 {
					invalidateRectProc.Call(old, 0, 0)
				}
				invalidateRectProc.Call(h, 0, 0)
			}
		}
		if kind == skinList && h == hotControl {
			hit, _, _ := sendMessage.Call(h, 0x01a9, 0, l)
			row := int32(hit & 0xffff)
			var r nativeRect
			ok, _, _ := sendMessage.Call(h, 0x0198, uintptr(row), uintptr(unsafe.Pointer(&r)))
			y := int32(int16(l >> 16))
			if hit>>16 != 0 || int32(ok) == -1 || y < r.Top || y >= r.Bottom {
				row = -1
			}
			hoverRow(h, row)
		}
	case wmVScroll, wmMouseWheel, listReset:
		if h == hotControl && kind == skinList {
			hoverRow(h, -1)
		}
	case 0x02a3, 0x0082, 0x0018: // 离开、销毁或隐藏
		if hotControl == h {
			hotControl = 0
			hotRow = -1
			if m == 0x02a3 {
				invalidateRectProc.Call(h, 0, 0)
			}
		}
	}
	if (kind == skinButton || kind == skinList) && m != 0x0082 {
		r, _, _ := defSubclass.Call(h, uintptr(m), w, l)
		return r
	}
	switch m {
	case wmPaint:
		var p paintData
		dc, _, _ := u32.NewProc("BeginPaint").Call(h, uintptr(unsafe.Pointer(&p)))
		paintSkin(h, dc, kind)
		u32.NewProc("EndPaint").Call(h, uintptr(unsafe.Pointer(&p)))
		return 0
	case 0x0318: // WM_PRINTCLIENT
		paintSkin(h, w, kind)
		return 0
	case 0x0014: // WM_ERASEBKGND
		return 1
	case 0x0082: // WM_NCDESTROY
		removeSubclass.Call(h, subclassCallback, kind)
	}
	r, _, _ := defSubclass.Call(h, uintptr(m), w, l)
	switch m {
	case 0x0007, 0x0008, 0x000a, 0x0101, 0x0202, 0x00f1, 0x014e, 0x014b, 0x0143, 0x014f, 0x0153:
		invalidateRectProc.Call(h, 0, 1)
	}
	return r
}

func comboLabel(h uintptr, index uintptr) string {
	if int32(index) < 0 {
		return "请选择"
	}
	n, _, _ := sendMessage.Call(h, 0x0149, index, 0) // CB_GETLBTEXTLEN
	if int32(n) < 0 || n > 32767 {
		return "请查看执行结果中的完整路径"
	}
	buf := make([]uint16, n+1)
	sendMessage.Call(h, 0x0148, index, uintptr(unsafe.Pointer(&buf[0])))
	return syscall.UTF16ToString(buf)
}

func fillRect(dc uintptr, r nativeRect, color uintptr) {
	setDCBrushColorProc.Call(dc, color)
	brush, _, _ := getStockObjectProc.Call(18)
	u32.NewProc("FillRect").Call(dc, uintptr(unsafe.Pointer(&r)), brush)
}

func stroke(dc uintptr, color uintptr, width int32, points ...point) {
	if len(points) < 2 {
		return
	}
	pen, _, _ := g32.NewProc("CreatePen").Call(0, uintptr(width), color)
	old, _, _ := selectObjectProc.Call(dc, pen)
	g32.NewProc("Polyline").Call(dc, uintptr(unsafe.Pointer(&points[0])), uintptr(len(points)))
	runtime.KeepAlive(points)
	selectObjectProc.Call(dc, old)
	deleteObject.Call(pen)
}

func paintSkin(h, dc, kind uintptr) {
	var r nativeRect
	getClientRectProc.Call(h, uintptr(unsafe.Pointer(&r)))
	fillRect(dc, r, ui.surface)
	dpi := mainView.dpi
	if dpi <= 0 {
		dpi = 96
	}
	focus, _, _ := u32.NewProc("GetFocus").Call()
	enabled, _, _ := u32.NewProc("IsWindowEnabled").Call(h)
	ink, border := uintptr(ui.ink), uintptr(ui.line)
	if hotControl == h && enabled != 0 {
		border = ui.muted
	}
	if focus == h {
		border = ui.accent
	}
	if enabled == 0 {
		ink = ui.muted
	}
	if kind == skinCombo {
		r.Right--
		r.Bottom--
		fill := uintptr(ui.surface)
		if enabled == 0 {
			fill = ui.canvas
		}
		rounded(dc, r, fill, border, dpi)
		if focus == h {
			pad := scale(3, dpi)
			fillRect(dc, nativeRect{pad, r.Bottom - scale(2, dpi), r.Right - pad, r.Bottom}, ui.accent)
		}
		index, _, _ := sendMessage.Call(h, comboGetSelection, 0, 0)
		label := r
		label.Left += scale(10, dpi)
		label.Right -= scale(32, dpi)
		drawLabel(dc, comboLabel(h, index), label, ink, mainView.fonts[0], 0x8024)
		x, y := r.Right-scale(17, dpi), r.Bottom/2
		stroke(dc, ink, scale(1, dpi), point{x - scale(4, dpi), y - scale(2, dpi)}, point{x, y + scale(2, dpi)}, point{x + scale(4, dpi), y - scale(2, dpi)})
		return
	}
	if focus == h {
		outer := r
		outer.Right--
		outer.Bottom--
		rounded(dc, outer, ui.active, ui.active, dpi)
	}
	box := nativeRect{scale(2, dpi), (r.Bottom - scale(18, dpi)) / 2, scale(20, dpi), (r.Bottom + scale(18, dpi)) / 2}
	check, _, _ := sendMessage.Call(h, checkGet, 0, 0)
	fill := uintptr(ui.surface)
	if focus != h && hotControl != h {
		border = ui.muted
	}
	if check == checked {
		fill, border = ui.accent, ui.accent
	}
	rounded(dc, box, fill, border, dpi)
	if check == checked {
		x, y := box.Left, box.Top
		stroke(dc, ui.onAccent, scale(2, dpi), point{x + scale(4, dpi), y + scale(9, dpi)}, point{x + scale(8, dpi), y + scale(13, dpi)}, point{x + scale(14, dpi), y + scale(5, dpi)})
	}
	buf := make([]uint16, 512)
	u32.NewProc("GetWindowTextW").Call(h, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	label := r
	label.Left = scale(30, dpi)
	drawLabel(dc, syscall.UTF16ToString(buf), label, ink, mainView.fonts[0], 0x8024)
}

func drawComboItem(l unsafe.Pointer) uintptr {
	d := (*drawItemData)(l)
	fill, ink := uintptr(ui.surface), uintptr(ui.ink)
	if d.State&1 != 0 {
		fill, ink = ui.active, ui.ink
	}
	fillRect(d.DC, d.Rect, fill)
	r := d.Rect
	r.Left += scale(10, mainView.dpi)
	r.Right -= scale(10, mainView.dpi)
	drawLabel(d.DC, comboLabel(d.Window, uintptr(d.ItemID)), r, ink, mainView.fonts[0], 0x8024)
	return 1
}
