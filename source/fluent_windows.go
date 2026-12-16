//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

const (
	homeID      = 504
	themeID     = 505
	centerText  = 0x825 // DT_NOPREFIX | DT_SINGLELINE | DT_VCENTER | DT_CENTER
	fontSection = 4
	fontCaption = 5
	fontSymbol  = 6
	fontTiny    = 7
	fontTile    = 8
	fontCount   = 9
)

var fontSizes = [fontCount]int32{15, 13, 24, 16, 18, 14, 16, 12, 24}

type uiPalette struct {
	canvas, surface, ink, muted, accent, onAccent, border, line, tabs, hover, active, pressed, disabled, onDisabled uintptr
	warning, onWarning, info, onInfo                                                                                uintptr
	tile, glyph                                                                                                     [3]uintptr
}

// 调色板使用 RGB 十六进制。GDI 的 COLORREF 按 BGR 存储。
func rgb(v uintptr) uintptr { return (v&255)<<16 | v&0xff00 | v>>16 }

// 固定底色上的透明描边仅在初始化时合成一次。
func blend(base, foreground, percent uintptr) uintptr {
	var result uintptr
	for shift := 0; shift < 24; shift += 8 {
		a, b := (base>>shift)&255, (foreground>>shift)&255
		result |= ((a*(100-percent) + b*percent + 50) / 100) << shift
	}
	return result
}

func makePalette(dark bool) uiPalette {
	p := uiPalette{
		canvas: rgb(0xf5f8f9), surface: rgb(0xffffff), ink: rgb(0x1b2c33), muted: rgb(0x586875),
		accent: rgb(0x0b8060), onAccent: rgb(0xffffff), tabs: rgb(0xe7edef), active: rgb(0xe3f5ee),
		warning: rgb(0xfff7e9), onWarning: rgb(0x795016), info: rgb(0xeff5fe), onInfo: rgb(0x275579),
		tile:  [3]uintptr{rgb(0xe0f5ec), rgb(0xe7f0ff), rgb(0xf0ebff)},
		glyph: [3]uintptr{rgb(0x087956), rgb(0x2064bf), rgb(0x7151ba)},
	}
	if dark {
		p = uiPalette{
			canvas: rgb(0x191d21), surface: rgb(0x23292e), ink: rgb(0xf1f5f7), muted: rgb(0xb4c2cc),
			accent: rgb(0x6de0bd), onAccent: rgb(0x10352b), tabs: rgb(0x2c3339), active: rgb(0x21483f),
			warning: rgb(0x3b3225), onWarning: rgb(0xffdb9a), info: rgb(0x23384b), onInfo: rgb(0xbddcff),
			tile:  [3]uintptr{rgb(0x203f36), rgb(0x243c56), rgb(0x39324d)},
			glyph: [3]uintptr{rgb(0x6de0bd), rgb(0x95c3ff), rgb(0xcdb3ff)},
		}
	}
	p.border = blend(p.surface, p.ink, 11)
	p.line = blend(p.surface, p.ink, 24)
	p.hover = blend(p.surface, p.accent, 7)
	p.pressed = blend(p.accent, p.onAccent, 18)
	p.disabled = blend(p.surface, p.ink, 8)
	p.onDisabled = blend(p.surface, p.ink, 58)
	return p
}

var lightPalette, darkPalette = makePalette(false), makePalette(true)
var ui = &lightPalette
var modeOptions = [...]struct{ key, title, description, icon string }{
	{"choiceDLL", "OPPO DLL 修复", "改名停用 OPPO 的虚拟网卡组件，可能影响 USB 连接和投屏。", "\uE90F"},
	{"choiceYAML", "Clash / Mihomo 配置", "需要 USB 连接时，优先为 TUN 指定联网的 Wi-Fi 或以太网。", "\uE774"},
	{"choiceForward", "IPv4 转发修复", "选对网卡后仍然断网时，先检测转发状态，再决定是否临时关闭。", "\uE8AB"},
}

func modeIndex(key string) int32 {
	for i, m := range modeOptions {
		if key == m.key {
			return int32(i)
		}
	}
	return -1
}
func homeLayout(w, h int32) (int32, int32) { return max(24, (w-840)/2), max(0, (h-contentHeight)/3) }
func noticePalette() (uintptr, uintptr) {
	if currentMode == modeYAML {
		return ui.info, ui.onInfo
	}
	return ui.warning, ui.onWarning
}
func themeLabel() string {
	if ui == &darkPalette {
		return "切换到浅色模式"
	}
	return "切换到深色模式"
}

func windowsPrefersDark() bool {
	key := pstr("Software\\Microsoft\\Windows\\CurrentVersion\\Themes\\Personalize")
	name := pstr("AppsUseLightTheme")
	var value uint32
	size := uint32(4)
	ret, _, _ := syscall.NewLazyDLL("advapi32.dll").NewProc("RegGetValueW").Call(0x80000001, uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(name)), 0x10, 0, uintptr(unsafe.Pointer(&value)), uintptr(unsafe.Pointer(&size)))
	return ret == 0 && value == 0
}

// 不写注册表，不重建窗口，不改变焦点、选择或确认状态。
func toggleTheme() {
	if ui == &lightPalette {
		ui = &darkPalette
	} else {
		ui = &lightPalette
	}
	for _, v := range []*uiView{&mainView, &chooserView, &backupView} {
		if v.hwnd == 0 {
			continue
		}
		for _, c := range v.controls {
			if c.key == "chromeTheme" {
				text(c.hwnd, themeLabel())
			}
		}
		u32.NewProc("RedrawWindow").Call(v.hwnd, 0, 0, 0x185)
	}
}

var drawAppIcon = u32.NewProc("DrawIconEx")

func paintHeader(dc uintptr, v *uiView, w int32) {
	dpi := v.dpi
	fillRect(dc, nativeRect{0, 0, scale(w, dpi), scale(captionHeight, dpi)}, ui.canvas)
	if v == &mainView && currentMode != modeNone {
		return
	}
	if v.headerIcon != 0 {
		size := uintptr(scale(24, dpi))
		ok, _, _ := drawAppIcon.Call(dc, uintptr(scale(15, dpi)), uintptr(scale(9, dpi)), v.headerIcon, size, size, 0, 0, 3)
		if ok != 0 {
			return
		}
	}
	badge := nativeRect{scale(15, dpi), scale(9, dpi), scale(39, dpi), scale(33, dpi)}
	roundBox(dc, badge, ui.accent, ui.accent, dpi, 6)
	drawLabel(dc, "\uE8AB", badge, ui.onAccent, v.fonts[fontSymbol], centerText)
}

// 首页小图使用固定数量的 GDI 图元，尺寸随显示器 DPI 缩放。
func drawConnection(dc uintptr, rect nativeRect, dpi int32) {
	box := func(x, y, w, h int32) nativeRect {
		return nativeRect{rect.Left + scale(x, dpi), rect.Top + scale(y, dpi), rect.Left + scale(x+w, dpi), rect.Top + scale(y+h, dpi)}
	}
	shell := blend(ui.canvas, ui.accent, 75)
	roundBox(dc, box(6, 13, 84, 52), ui.tile[0], shell, dpi, 6)
	drawLabel(dc, "\uE701", box(6, 13, 84, 51), ui.accent, mainView.fonts[fontTile], centerText)
	rounded(dc, box(0, 62, 96, 5), shell, shell, dpi)
	roundBox(dc, box(80, 22, 30, 49), ui.surface, ui.accent, dpi, 5)
	drawLabel(dc, "\uE73E", box(81, 25, 28, 40), ui.accent, mainView.fonts[fontSymbol], centerText)
	fillRect(dc, box(91, 65, 8, 1), shell)
}

func drawFocus(d *drawItemData, dpi int32) {
	if d.State&0x10 == 0 || d.State&0x200 != 0 {
		return
	}
	r := d.Rect
	pad := scale(4, dpi)
	r.Left += pad
	r.Right -= pad
	r.Top += pad
	r.Bottom -= pad
	u32.NewProc("DrawFocusRect").Call(d.DC, uintptr(unsafe.Pointer(&r)))
}

func drawModeOption(d *drawItemData, i int) {
	item := modeOptions[i]
	dc, r, dpi := d.DC, d.Rect, mainView.dpi
	s := func(n int32) int32 { return scale(n, dpi) }
	if currentMode == modeNone {
		fill, line := ui.surface, ui.border
		if isHot(d) {
			fill, line = ui.hover, ui.line
		}
		if d.State&1 != 0 {
			fill, line = ui.active, ui.accent
		}
		fillRect(dc, r, ui.canvas)
		roundBox(dc, r, fill, line, dpi, 8)
		plate := nativeRect{s(20), s(24), s(68), s(72)}
		roundBox(dc, plate, ui.tile[i], ui.tile[i], dpi, 8)
		drawLabel(dc, item.icon, plate, ui.glyph[i], mainView.fonts[fontTile], centerText)
		drawLabel(dc, item.title, nativeRect{s(86), s(18), r.Right - s(43), s(47)}, ui.ink, mainView.fonts[fontSection], 0x8824)
		drawLabel(dc, item.description, nativeRect{s(86), s(50), r.Right - s(40), s(76)}, ui.muted, mainView.fonts[1], 0x8824)
		drawLabel(dc, "\uE76C", nativeRect{r.Right - s(45), 0, r.Right - s(10), r.Bottom}, ui.muted, mainView.fonts[fontTiny], centerText)
		return
	}
	fill, ink := ui.tabs, ui.muted
	if isHot(d) {
		fill, ink = ui.surface, ui.ink
	}
	if d.State&1 != 0 {
		fill, ink = ui.active, ui.ink
	}
	if currentMode == repairMode(i+1) {
		fill, ink = ui.accent, ui.onAccent
	}
	fillRect(dc, r, ui.tabs)
	rounded(dc, r, fill, fill, dpi)
	drawLabel(dc, item.title, r, ink, mainView.fonts[fontCaption], centerText)
}

func drawAction(d *drawItemData, v *uiView, title string) {
	r, dc, dpi := d.Rect, d.DC, v.dpi
	bg := ui.surface
	chrome := d.ID == themeID || d.ID == homeID || d.ID == helpID
	if v != &mainView || chrome {
		bg = ui.canvas
	}
	fillRect(dc, r, bg)
	if chrome {
		if isHot(d) || d.State&1 != 0 {
			rounded(dc, r, ui.tabs, ui.tabs, dpi)
		}
		glyph := "\uE72B"
		switch d.ID {
		case themeID:
			glyph = "\uE708"
			if ui == &darkPalette {
				glyph = "\uE706"
			}
		case helpID:
			drawLabel(dc, title, r, ui.ink, v.fonts[fontCaption], centerText)
			return
		}
		drawLabel(dc, glyph, r, ui.ink, v.fonts[fontSymbol], centerText)
		return
	}
	primary := d.ID == renameDll || d.ID == restoreDll || d.ID == openChooser || d.ID == chooseConfirm || d.ID == backupConfirmID || d.ID == forwardPrimary
	fill, line, ink := ui.surface, ui.line, ui.ink
	switch {
	case d.State&4 != 0:
		fill, line, ink = ui.disabled, ui.disabled, ui.onDisabled
	case primary:
		fill, ink = ui.accent, ui.onAccent
		if isHot(d) {
			fill = blend(fill, ink, 9)
		}
		if d.State&1 != 0 {
			fill = ui.pressed
		}
		line = fill
	case d.State&1 != 0:
		fill, line = ui.active, ui.accent
	case isHot(d):
		fill, line = ui.hover, ui.muted
	}
	rounded(dc, r, fill, line, dpi)
	drawLabel(dc, title, r, ink, v.fonts[fontCaption], centerText)
}

func drawListRow(d *drawItemData, v *uiView, glyph string) {
	fill, ink := ui.surface, ui.muted
	if isHot(d) && int32(d.ItemID) == hotRow {
		fill = ui.hover
	}
	if d.State&1 != 0 {
		fill, ink = ui.active, ui.accent
	}
	fillRect(d.DC, d.Rect, fill)
	if int32(d.ItemID) < 0 {
		return
	}
	sym := d.Rect
	sym.Left += scale(8, v.dpi)
	sym.Right = sym.Left + scale(28, v.dpi)
	drawLabel(d.DC, glyph, sym, ink, v.fonts[fontSymbol], centerText)
	if d.State&1 != 0 {
		r := d.Rect
		r.Right = r.Left + scale(3, v.dpi)
		r.Top += scale(8, v.dpi)
		r.Bottom -= scale(8, v.dpi)
		rounded(d.DC, r, ui.accent, ui.accent, v.dpi)
	}
}
