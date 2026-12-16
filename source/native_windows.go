//go:build windows

package main

import (
	"runtime"
	"syscall"
	"unsafe"
)

const (
	wmSize                       = 0x0005
	wmPaint                      = 0x000f
	wmDrawItem                   = 0x002b
	wmMeasureItem                = 0x002c
	wmGetMinMaxInfo              = 0x0024
	wmCtlColorButton             = 0x0135
	wmCtlColorEdit               = 0x0133
	wmCtlColorList               = 0x0134
	wmCtlColorStatic             = 0x0138
	wmVScroll                    = 0x0115
	wmMouseWheel                 = 0x020a
	wmDPIChanged                 = 0x02e0
	wmScanDone                   = 0x8002
	bsOwnerDraw                  = 0x000b
	modeNone          repairMode = 0
	modeDLL           repairMode = 1
	modeYAML          repairMode = 2
	modeForward       repairMode = 3
	modeAny           repairMode = -1
	chooseDLLMode                = 501
	chooseYAMLMode               = 502
	chooseForwardMode            = 503
	checkDLLReady                = 104
	contentHeight     int32      = 524
	mainPanelTop      int32      = 102
	mainPanelBottom   int32      = 388
)

type repairMode int
type minMaxData struct{ Reserved, MaxSize, MaxPosition, MinTrack, MaxTrack point }
type nativeRect struct{ Left, Top, Right, Bottom int32 }
type paintData struct {
	DC              uintptr
	Erase           int32
	Rect            nativeRect
	Restore, Update int32
	Reserved        [32]byte
}
type drawItemData struct {
	Type, ID, ItemID, Action, State uint32
	Window, DC                      uintptr
	Rect                            nativeRect
	Data                            uintptr
}
type scrollData struct {
	Size, Mask uint32
	Min, Max   int32
	Page       uint32
	Pos, Track int32
}
type monitorData struct {
	Size          uint32
	Monitor, Work nativeRect
	Flags         uint32
}
type uiControl struct {
	hwnd       uintptr
	x, y, w, h int32
	role       int
	mode       repairMode
	key        string
	placed     nativeRect // 上次布置的位置，单位为物理像素
	clip       nativeRect
	visible    bool
}
type uiView struct {
	hwnd       uintptr
	dpi        int32
	fonts      [fontCount]uintptr
	headerIcon uintptr
	controls   []uiControl
	scroll     int32
	layingOut  bool
}

var (
	setPenColor         = g32.NewProc("SetDCPenColor")
	roundRect           = g32.NewProc("RoundRect")
	postMessageProc     = u32.NewProc("PostMessageW")
	getClientRectProc   = u32.NewProc("GetClientRect")
	setPosProc          = u32.NewProc("SetWindowPos")
	moveWindowProc      = u32.NewProc("MoveWindow")
	invalidateRectProc  = u32.NewProc("InvalidateRect")
	setScrollInfoProc   = u32.NewProc("SetScrollInfo")
	getScrollInfoProc   = u32.NewProc("GetScrollInfo")
	getDPIProc          = u32.NewProc("GetDpiForWindow")
	isDialogMessageProc = u32.NewProc("IsDialogMessageW")
	setFocusProc        = u32.NewProc("SetFocus")
	drawTextProc        = u32.NewProc("DrawTextW")
	selectObjectProc    = g32.NewProc("SelectObject")
	setTextColorProc    = g32.NewProc("SetTextColor")
	setBkColorProc      = g32.NewProc("SetBkColor")
	setBkModeProc       = g32.NewProc("SetBkMode")
	getStockObjectProc  = g32.NewProc("GetStockObject")
	setDCBrushColorProc = g32.NewProc("SetDCBrushColor")
)

// 所有 UTF-16 参数保留类型化引用，指针转换直接位于系统调用实参。
func text(h uintptr, s string) {
	p := pstr(s)
	setTextProc.Call(h, uintptr(unsafe.Pointer(p)))
	runtime.KeepAlive(p)
}
func alertFor(owner uintptr, title, body string, style uintptr) bool {
	b, t := pstr(body), pstr(title)
	r, _, _ := messageBox.Call(owner, uintptr(unsafe.Pointer(b)), uintptr(unsafe.Pointer(t)), style)
	runtime.KeepAlive(b)
	runtime.KeepAlive(t)
	return r == yes
}
func alert(title, body string, style uintptr) { alertFor(win, title, body, style) }
func ctrl(owner uintptr, class, title string, x, y, w, h int32, sty uint32, id uintptr) uintptr {
	c, t := pstr(class), pstr(title)
	hwnd, _, _ := createWindow.Call(0, uintptr(unsafe.Pointer(c)), uintptr(unsafe.Pointer(t)), uintptr(wChild|wVisible|sty), uintptr(x), uintptr(y), uintptr(w), uintptr(h), owner, id, 0, 0)
	runtime.KeepAlive(c)
	runtime.KeepAlive(t)
	return hwnd
}
func scale(value, dpi int32) int32 { return (value*dpi + 48) / 96 }
func (v *uiView) init(h uintptr) {
	v.hwnd = h
	v.dpi = 96
	if getDPIProc.Find() == nil {
		d, _, _ := getDPIProc.Call(h)
		if d != 0 {
			v.dpi = int32(d)
		}
	}
	v.makeFonts()
}
func (v *uiView) makeFonts() {
	// 标题栏按当前屏幕缩放选用相应尺寸的 EXE 图标。仅在创建和 DPI 变化时加载。
	v.freeHeaderIcon()
	inst, _, _ := getModule.Call(0)
	size := uintptr(scale(24, v.dpi))
	v.headerIcon, _, _ = u32.NewProc("LoadImageW").Call(inst, 1, 1, size, size, 0)
	old := v.fonts
	for i, size := range fontSizes {
		family := "Microsoft YaHei UI"
		weight := uintptr(400)
		if i >= 2 && i <= fontCaption {
			weight = 600
		}
		if i >= fontSymbol {
			family = "Segoe MDL2 Assets"
		}
		face := pstr(family)
		height := -scale(size, v.dpi)
		v.fonts[i], _, _ = createFont.Call(uintptr(int64(height)), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(face)))
		runtime.KeepAlive(face)
	}
	for _, c := range v.controls {
		v.setMetrics(c)
	}
	for _, f := range old {
		if f != 0 {
			deleteObject.Call(f)
		}
	}
}
func (v *uiView) freeHeaderIcon() {
	if v.headerIcon != 0 {
		u32.NewProc("DestroyIcon").Call(v.headerIcon)
		v.headerIcon = 0
	}
}

func (v *uiView) close() {
	v.freeHeaderIcon()
	for _, f := range v.fonts {
		if f != 0 {
			deleteObject.Call(f)
		}
	}
	*v = uiView{}
}
func (v *uiView) add(class, title string, x, y, w, h int32, style uint32, id uintptr, role int, mode repairMode, key string) uintptr {
	hwnd := ctrl(v.hwnd, class, title, 0, 0, 1, 1, style, id)
	if hwnd == 0 {
		panic("无法创建界面控件")
	}
	if class == "EDIT" && style&wScroll != 0 {
		skinControl(hwnd, skinText)
	}
	if class == "LISTBOX" {
		skinControl(hwnd, skinList)
	}
	if class == "BUTTON" && style&15 == bsOwnerDraw {
		skinControl(hwnd, skinButton)
	}
	c := uiControl{hwnd: hwnd, x: x, y: y, w: w, h: h, role: role, mode: mode, key: key, visible: true}
	v.controls = append(v.controls, c)
	v.setMetrics(c)
	return hwnd
}
func (v *uiView) size() (int32, int32) {
	var r nativeRect
	getClientRectProc.Call(v.hwnd, uintptr(unsafe.Pointer(&r)))
	return r.Right * 96 / v.dpi, r.Bottom * 96 / v.dpi
}

// 字体、行高和下拉宽度仅在创建控件或 DPI 变化时设置。
func (v *uiView) setMetrics(c uiControl) {
	sendMessage.Call(c.hwnd, wmFont, v.fonts[c.role], 0)
	if c.key == "list" {
		sendMessage.Call(c.hwnd, 0x01a0, 0, uintptr(scale(48, v.dpi)))
	}
	if c.isCombo() {
		sendMessage.Call(c.hwnd, 0x0153, ^uintptr(0), uintptr(scale(28, v.dpi)))
		sendMessage.Call(c.hwnd, 0x0153, 0, uintptr(scale(32, v.dpi)))
		sendMessage.Call(c.hwnd, 0x0160, uintptr(scale(680, v.dpi)), 0)
	}
}
func (c *uiControl) isCombo() bool {
	return c.key == "dllChoice" || c.key == "proxyChoice" || c.key == "forwardChoice"
}
func (v *uiView) place(c *uiControl, x, y, w, h int32) {
	if c.isCombo() {
		h = 220
	}
	bounds := nativeRect{scale(x, v.dpi), scale(y, v.dpi), scale(w, v.dpi), scale(h, v.dpi)}
	if c.placed == bounds {
		return
	}
	c.placed = bounds
	// 交给消息队列合并绘制，避免每移动一个控件就同步刷新。
	setPosProc.Call(c.hwnd, 0, uintptr(bounds.Left), uintptr(bounds.Top), uintptr(bounds.Right), uintptr(bounds.Bottom), 0x14)
}
func (c *uiControl) show(on bool) {
	if on == c.visible {
		return
	}
	c.visible = on
	cmd := uintptr(0)
	if on {
		cmd = 5
	}
	showWindow.Call(c.hwnd, cmd)
}
func (v *uiView) layoutMain() {
	if v.hwnd == 0 || v.layingOut {
		return
	}
	v.layingOut = true
	defer func() { v.layingOut = false }()
	w, h := v.size()
	maxScroll := contentHeight - h
	if maxScroll < 0 {
		maxScroll = 0
	}
	if v.scroll < 0 {
		v.scroll = 0
	}
	if v.scroll > maxScroll {
		v.scroll = maxScroll
	}
	si := scrollData{Size: uint32(unsafe.Sizeof(scrollData{})), Mask: 0x17, Max: contentHeight - 1, Page: uint32(h), Pos: v.scroll}
	setScrollInfoProc.Call(v.hwnd, 1, uintptr(unsafe.Pointer(&si)), 1)
	w, _ = v.size()
	extraHeight := h - contentHeight
	if extraHeight < 0 {
		extraHeight = 0
	}
	for i := range v.controls {
		c := &v.controls[i]
		x, y, cw, ch := c.x, c.y, c.w, c.h
		if x < 0 {
			x = w + x
		}
		if cw < 0 {
			cw = w + cw - x
		}
		if index := modeIndex(c.key); index >= 0 {
			if currentMode == modeNone {
				inset, offset := homeLayout(w, h)
				x, y, cw, ch = inset, 144+offset+index*108, w-2*inset, 96
			} else {
				cw = (w - 48) / 3
				x = 20 + index*(cw+4)
			}
		}
		if c.mode == modeNone {
			inset, offset := homeLayout(w, h)
			x += inset - 24
			y += offset
			cw -= 2 * (inset - 24)
		}
		if len(c.key) == 11 && c.key[:10] == "yamlAction" {
			cw = (w - 88) / 4
			x = 32 + int32(c.key[10]-'0')*(cw+8)
		}
		if c.key == "result" {
			ch += extraHeight
		}
		if c.key == "footer" || c.key == "footerVersion" {
			y += extraHeight
			if currentMode == modeNone {
				inset, offset := homeLayout(w, h)
				y = 482 + offset
				if c.key == "footer" {
					x += inset - 24
					cw -= 2 * (inset - 24)
				} else {
					x -= inset - 24
				}
			}
		}
		fixed := isChromeControl(*c)
		if !fixed {
			y -= v.scroll
		}
		visible := c.mode == modeAny || c.mode == currentMode
		if currentMode == modeNone && (c.key == "result" || c.key == "resultTitle" || c.key == "chromeBack") {
			visible = false
		}
		if !visible || (!fixed && y+ch <= captionHeight) {
			c.show(false)
			continue
		}
		v.place(c, x, y, cw, ch)
		var clip nativeRect
		if !fixed && y < captionHeight {
			clip = nativeRect{0, scale(captionHeight-y, v.dpi), scale(cw, v.dpi), scale(ch, v.dpi)}
		}
		if c.clip != clip {
			var region uintptr
			if clip.Top > 0 {
				region, _, _ = g32.NewProc("CreateRectRgn").Call(0, uintptr(clip.Top), uintptr(clip.Right), uintptr(clip.Bottom))
			}
			if ok, _, _ := u32.NewProc("SetWindowRgn").Call(c.hwnd, region, 1); ok != 0 {
				c.clip = clip
			} else if region != 0 {
				deleteObject.Call(region)
			}
		}
		c.show(true)
	}
	invalidateRectProc.Call(v.hwnd, 0, 1)
}
func (v *uiView) layoutChooser() {
	if v.hwnd == 0 {
		return
	}
	w, h := v.size()
	detailHeight := int32(108)
	if h < 400 {
		detailHeight = 64
	}
	listHeight := h - 242 - detailHeight
	if listHeight < 30 {
		listHeight = 30
	}
	for i := range v.controls {
		c := &v.controls[i]
		x, y, cw, ch := c.x, c.y, c.w, c.h
		if x < 0 {
			x = w + x
		}
		if cw < 0 {
			cw = w + cw - x
		}
		switch c.key {
		case "list":
			ch = listHeight
		case "details":
			y = 92 + listHeight + 12
			ch = detailHeight
		case "hint":
			y = h - 122
		case "status":
			y = h - 91
		case "refresh":
			y = h - 53
		case "confirm":
			x = w - 340
			y = h - 53
		case "cancel":
			x = w - 132
			y = h - 53
		}
		v.place(c, x, y, cw, ch)
	}
	invalidateRectProc.Call(v.hwnd, 0, 1)
}
func controlColors(dc, control uintptr) uintptr {
	color := uintptr(ui.surface)
	ink := uintptr(ui.ink)
find:
	for _, view := range []*uiView{&mainView, &chooserView, &backupView} {
		for _, c := range view.controls {
			if c.hwnd == control {
				if view == &mainView && (c.mode == modeNone || isChromeControl(c) || c.key == "footer" || c.key == "footerVersion") {
					color = ui.canvas
				}

				if c.role == 1 {
					ink = ui.muted
				}
				if c.key == "notice" {
					color, ink = noticePalette()
				}
				if view != &mainView && c.key != "list" && c.key != "details" {
					color = ui.canvas
				}
				break find
			}
		}
	}
	setBkModeProc.Call(dc, 2)
	setBkColorProc.Call(dc, color)
	setTextColorProc.Call(dc, ink)
	setDCBrushColorProc.Call(dc, color)
	brush, _, _ := getStockObjectProc.Call(18)
	return brush
}
func minimumWindowSize(h uintptr, l unsafe.Pointer, isChooser bool) {
	style, _, _ := u32.NewProc("GetWindowLongPtrW").Call(h, ^uintptr(15))
	height := int32(240)
	if isChooser {
		height = 380
	}
	r := windowBounds(h, 600, height, uint32(style))
	info := (*minMaxData)(l)
	info.MinTrack = point{r.Right - r.Left, r.Bottom - r.Top}
	monitor, _, _ := u32.NewProc("MonitorFromWindow").Call(h, 2)
	work := monitorData{Size: uint32(unsafe.Sizeof(monitorData{}))}
	if ok, _, _ := u32.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&work))); ok != 0 {
		info.MaxPosition = point{work.Work.Left - work.Monitor.Left, work.Work.Top - work.Monitor.Top}
		info.MaxSize = point{work.Work.Right - work.Work.Left, work.Work.Bottom - work.Work.Top}
	}
}
func rounded(dc uintptr, r nativeRect, fill, border uintptr, dpi int32) {
	roundBox(dc, r, fill, border, dpi, 4)
}
func roundBox(dc uintptr, r nativeRect, fill, border uintptr, dpi, radius int32) {
	// 使用 DC 自带的画笔和画刷，描边固定为一个物理像素。
	brush, _, _ := getStockObjectProc.Call(18)
	pen, _, _ := getStockObjectProc.Call(19)
	oldFill, _, _ := setDCBrushColorProc.Call(dc, fill)
	oldLine, _, _ := setPenColor.Call(dc, border)
	oldBrush, _, _ := selectObjectProc.Call(dc, brush)
	oldPen, _, _ := selectObjectProc.Call(dc, pen)
	roundRect.Call(dc, uintptr(int64(r.Left)), uintptr(int64(r.Top)), uintptr(int64(r.Right)), uintptr(int64(r.Bottom)), uintptr(scale(2*radius, dpi)), uintptr(scale(2*radius, dpi)))
	selectObjectProc.Call(dc, oldBrush)
	selectObjectProc.Call(dc, oldPen)
	setDCBrushColorProc.Call(dc, oldFill)
	setPenColor.Call(dc, oldLine)
}
func drawLabel(dc uintptr, s string, r nativeRect, color, font uintptr, flags uintptr) {
	p := pstr(s)
	old, _, _ := selectObjectProc.Call(dc, font)
	setBkModeProc.Call(dc, 1)
	setTextColorProc.Call(dc, color)
	drawTextProc.Call(dc, uintptr(unsafe.Pointer(p)), ^uintptr(0), uintptr(unsafe.Pointer(&r)), flags)
	runtime.KeepAlive(p)
	selectObjectProc.Call(dc, old)
}
func drawButton(l unsafe.Pointer) uintptr {
	d := (*drawItemData)(l)
	if d.ID >= chromeMin && d.ID <= chromeClose {
		return drawChrome(l)
	}
	view := &mainView
	parent, _, _ := u32.NewProc("GetParent").Call(d.Window)
	if parent == chooser && chooser != 0 {
		view = &chooserView
	}
	if parent == backupWindow && backupWindow != 0 {
		view = &backupView
	}
	if d.ID >= chooseDLLMode && d.ID <= chooseForwardMode {
		drawModeOption(d, int(d.ID-chooseDLLMode))
	} else {
		var buf [96]uint16
		u32.NewProc("GetWindowTextW").Call(d.Window, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		drawAction(d, view, syscall.UTF16ToString(buf[:]))
	}
	drawFocus(d, view.dpi)
	return 1
}
func paintMain(h uintptr) {
	var p paintData
	dc, _, _ := u32.NewProc("BeginPaint").Call(h, uintptr(unsafe.Pointer(&p)))
	fillRect(dc, p.Rect, ui.canvas)
	w, clientHeight := mainView.size()
	dpi := mainView.dpi
	box := func(x, y, right, bottom int32) nativeRect {
		return nativeRect{scale(x, dpi), scale(y-mainView.scroll, dpi), scale(right, dpi), scale(bottom-mainView.scroll, dpi)}
	}
	saved, _, _ := g32.NewProc("SaveDC").Call(dc)
	g32.NewProc("IntersectClipRect").Call(dc, 0, uintptr(scale(captionHeight, dpi)), uintptr(scale(w, dpi)), uintptr(scale(clientHeight, dpi)))
	extra := max(clientHeight-contentHeight, 0)
	footerY, footerX := 494+extra, int32(23)
	if currentMode == modeNone {
		inset, offset := homeLayout(w, clientHeight)
		footerX, footerY = inset, 482+offset
		drawConnection(dc, box(w-inset-130, 52+offset, w-inset, 131+offset), dpi)
	} else {
		roundBox(dc, box(16, 50, w-16, 94), ui.tabs, ui.tabs, dpi, 8)
		roundBox(dc, box(16, mainPanelTop, w-16, mainPanelBottom), ui.surface, ui.border, dpi, 8)
		fill, ink := noticePalette()
		roundBox(dc, box(32, 274, w-32, 328), fill, fill, dpi, 6)
		icon := "\uE7BA"
		if currentMode == modeYAML {
			icon = "\uE946"
		}
		drawLabel(dc, icon, box(40, 281, 63, 302), ink, mainView.fonts[fontSymbol], centerText)
		roundBox(dc, box(16, 396, w-16, 480+extra), ui.surface, ui.border, dpi, 8)
		drawLabel(dc, "\uE9D5", box(31, 405, 49, 427), ui.accent, mainView.fonts[fontSymbol], centerText)
	}
	drawLabel(dc, "\uE72E", box(footerX, footerY, footerX+16, footerY+21), ui.muted, mainView.fonts[fontTiny], centerText)
	g32.NewProc("RestoreDC").Call(dc, saved)
	paintHeader(dc, &mainView, w)
	u32.NewProc("EndPaint").Call(h, uintptr(unsafe.Pointer(&p)))
}
func enable(h uintptr, on bool) {
	value := uintptr(0)
	if on {
		value = 1
	}
	enableWindow.Call(h, value)
}

// Win32 LPARAM 是机器字。坐标、控件高度、标志等必须一直保持整数类型，
// 否则 Go 扩栈时会把它们当成非法指针。仅在约定传递结构体的消息分支
// 内按指针读取，且不在回调返回后保留 Windows 提供的地址。
func structParam(raw uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&raw))
}

func handleDPI(view *uiView, w uintptr, l unsafe.Pointer) {
	dpi := int32(w & 0xffff)
	if dpi == 0 || view.hwnd == 0 || l == nil {
		return
	}
	// 先复制建议矩形，再给子控件发送会触发嵌套回调的字体及行高消息。
	r := *(*nativeRect)(l)
	if r.Right <= r.Left || r.Bottom <= r.Top {
		return
	}
	if view.dpi != dpi {
		view.dpi = dpi
		view.makeFonts()
	}
	u32.NewProc("SetWindowPos").Call(view.hwnd, 0, uintptr(int64(r.Left)), uintptr(int64(r.Top)), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), 0x14)
}
func windowBounds(owner uintptr, clientWidth, clientHeight int32, _ uint32) nativeRect {
	monitor, _, _ := u32.NewProc("MonitorFromWindow").Call(owner, 2)
	info := monitorData{Size: uint32(unsafe.Sizeof(monitorData{}))}
	u32.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&info)))
	if info.Work.Right <= info.Work.Left {
		info.Work = nativeRect{0, 0, 1024, 768}
	}
	dpi := int32(96)
	proc := syscall.NewLazyDLL("shcore.dll").NewProc("GetDpiForMonitor")
	if proc.Find() == nil {
		var x, y uint32
		if r, _, _ := proc.Call(monitor, 0, uintptr(unsafe.Pointer(&x)), uintptr(unsafe.Pointer(&y))); r == 0 && x != 0 {
			dpi = int32(x)
		}
	}
	r := nativeRect{0, 0, scale(clientWidth, dpi), scale(clientHeight, dpi)}
	w, h := r.Right-r.Left, r.Bottom-r.Top
	if max := info.Work.Right - info.Work.Left - 24; w > max {
		w = max
	}
	if max := info.Work.Bottom - info.Work.Top - 24; h > max {
		h = max
	}
	x, y := info.Work.Left+(info.Work.Right-info.Work.Left-w)/2, info.Work.Top+(info.Work.Bottom-info.Work.Top-h)/2
	return nativeRect{x, y, x + w, y + h}
}
func systemSmallIconSize(metric uintptr) uintptr {
	size, _, _ := u32.NewProc("GetSystemMetrics").Call(metric)
	return size
}
func registerNativeClass(name string, callback uintptr, bg uintptr) {
	class := pstr(name)
	inst, _, _ := getModule.Call(0)
	cursor, _, _ := loadCursor.Call(0, 32512)
	icon, _, _ := u32.NewProc("LoadIconW").Call(inst, 1)
	small, _, _ := u32.NewProc("LoadImageW").Call(inst, 1, 1, uintptr(systemSmallIconSize(49)), uintptr(systemSmallIconSize(50)), 0x8000)
	d := classDef{Icon: icon, SmallIcon: small, Size: uint32(unsafe.Sizeof(classDef{})), Style: 8, Proc: callback, Instance: inst, Cursor: cursor, Background: bg, ClassName: class}
	r, _, err := regClass.Call(uintptr(unsafe.Pointer(&d)))
	runtime.KeepAlive(class)
	runtime.KeepAlive(d)
	if r == 0 && err != syscall.Errno(1410) {
		panic(err)
	}
}
func createNativeWindow(name, title string, owner uintptr, width, height int32, style uint32) uintptr {
	r := windowBounds(owner, width, height, style)
	c, t := pstr(name), pstr(title)
	inst, _, _ := getModule.Call(0)
	h, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(c)), uintptr(unsafe.Pointer(t)), uintptr(style), uintptr(int64(r.Left)), uintptr(int64(r.Top)), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), owner, 0, inst, 0)
	runtime.KeepAlive(c)
	runtime.KeepAlive(t)
	if h == 0 {
		panic(err)
	}
	return h
}
