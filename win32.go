//go:build windows

// Copyright (C) 2026 Balanov (https://github.com/Balanov)
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	uxtheme  = windows.NewLazySystemDLL("uxtheme.dll")
	dwmapi   = windows.NewLazySystemDLL("dwmapi.dll")

	pRegisterClassExW              = user32.NewProc("RegisterClassExW")
	pCreateWindowExW               = user32.NewProc("CreateWindowExW")
	pDefWindowProcW                = user32.NewProc("DefWindowProcW")
	pShowWindow                    = user32.NewProc("ShowWindow")
	pUpdateWindow                  = user32.NewProc("UpdateWindow")
	pGetMessageW                   = user32.NewProc("GetMessageW")
	pTranslateMessage              = user32.NewProc("TranslateMessage")
	pDispatchMessageW              = user32.NewProc("DispatchMessageW")
	pPostQuitMessage               = user32.NewProc("PostQuitMessage")
	pPostMessageW                  = user32.NewProc("PostMessageW")
	pLoadCursorW                   = user32.NewProc("LoadCursorW")
	pLoadIconW                     = user32.NewProc("LoadIconW")
	pGetSystemMetrics              = user32.NewProc("GetSystemMetrics")
	pSendMessageW                  = user32.NewProc("SendMessageW")
	pSetWindowLongPtrW             = user32.NewProc("SetWindowLongPtrW")
	pCallWindowProcW               = user32.NewProc("CallWindowProcW")
	pGetClientRect                 = user32.NewProc("GetClientRect")
	pGetWindowRect                 = user32.NewProc("GetWindowRect")
	pInvalidateRect                = user32.NewProc("InvalidateRect")
	pBeginPaint                    = user32.NewProc("BeginPaint")
	pEndPaint                      = user32.NewProc("EndPaint")
	pGetDC                         = user32.NewProc("GetDC")
	pReleaseDC                     = user32.NewProc("ReleaseDC")
	pSetFocus                      = user32.NewProc("SetFocus")
	pSetWindowPos                  = user32.NewProc("SetWindowPos")
	pGetDpiForWindow               = user32.NewProc("GetDpiForWindow")
	pSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	pFillRect                      = user32.NewProc("FillRect")
	pDrawTextW                     = user32.NewProc("DrawTextW")
	pSetTextColor                  = gdi32.NewProc("SetTextColor")
	pSetBkMode                     = gdi32.NewProc("SetBkMode")
	pCreateCompatibleDC            = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap        = gdi32.NewProc("CreateCompatibleBitmap")
	pSelectObject                  = gdi32.NewProc("SelectObject")
	pBitBlt                        = gdi32.NewProc("BitBlt")
	pDeleteObject                  = gdi32.NewProc("DeleteObject")
	pDeleteDC                      = gdi32.NewProc("DeleteDC")
	pSystemParametersInfoW         = user32.NewProc("SystemParametersInfoW")
	pGetKeyState                   = user32.NewProc("GetKeyState")
	pSetTimer                      = user32.NewProc("SetTimer")
	pKillTimer                     = user32.NewProc("KillTimer")
	pPrintWindow                   = user32.NewProc("PrintWindow")

	pCreateFontIndirectW = gdi32.NewProc("CreateFontIndirectW")
	pCreateSolidBrush    = gdi32.NewProc("CreateSolidBrush")
	pCreatePen           = gdi32.NewProc("CreatePen")
	pRoundRect           = gdi32.NewProc("RoundRect")
	pEllipse             = gdi32.NewProc("Ellipse")
	pGetDIBits           = gdi32.NewProc("GetDIBits")

	pGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")

	pGetUserDefaultUILanguage = kernel32.NewProc("GetUserDefaultUILanguage")

	pShellExecuteW = shell32.NewProc("ShellExecuteW")

	pSetWindowTheme = uxtheme.NewProc("SetWindowTheme")

	pDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
)

const (
	wmSize          = 0x0005
	wmPaint         = 0x000F
	wmEraseBkgnd    = 0x0014
	wmCommand       = 0x0111
	wmTimer         = 0x0113
	wmMouseWheel    = 0x020A
	wmLButtonDown   = 0x0201
	wmKeyDown       = 0x0100
	wmGetText       = 0x000D
	wmSetText       = 0x000C
	wmSetFont       = 0x0030
	wmCtlColorEdit  = 0x0133
	wmSettingChange = 0x001A
	wmClose         = 0x0010
	enChange        = 0x0300

	wsOverlappedWindow = 0x00CF0000
	wsChild            = 0x40000000
	wsVisible          = 0x10000000
	wsTabStop          = 0x00010000
	esAutoHScroll      = 0x0080

	vkReturn  = 0x0D
	vkEscape  = 0x1B
	vkPrior   = 0x21
	vkNext    = 0x22
	vkEnd     = 0x23
	vkHome    = 0x24
	vkUp      = 0x26
	vkDown    = 0x28
	vkControl = 0x11
	vkZ       = 0x5A

	dtRight       = 0x0002
	dtVCenter     = 0x0004
	dtSingleLine  = 0x0020
	dtNoPrefix    = 0x0800
	dtEndEllipsis = 0x8000

	swpNoZOrder    = 0x0004
	swpNoActivate  = 0x0010
	transparentBkm = 1
	psNull         = 5
	srcCopy        = 0x00CC0020

	gwlpWndProc = -4
)

type rect struct{ Left, Top, Right, Bottom int32 }

type point struct{ X, Y int32 }

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type wndClassExW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type paintStruct struct {
	Hdc         uintptr
	FErase      int32
	RcPaint     rect
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type logFontW struct {
	Height         int32
	Width          int32
	Escapement     int32
	Orientation    int32
	Weight         int32
	Italic         byte
	Underline      byte
	StrikeOut      byte
	CharSet        byte
	OutPrecision   byte
	ClipPrecision  byte
	Quality        byte
	PitchAndFamily byte
	FaceName       [32]uint16
}

type bitmapInfoHeader struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

func rgb(r, g, b uint32) uintptr { return uintptr(r | g<<8 | b<<16) }

func u16(s string) []uint16 {
	v, err := windows.UTF16FromString(s)
	if err != nil {
		return []uint16{0}
	}
	return v
}

func openURI(uri string) {
	verb := u16("open")
	u := u16(uri)
	pShellExecuteW.Call(0, uintptr(unsafe.Pointer(&verb[0])), uintptr(unsafe.Pointer(&u[0])), 0, 0, 1)
}

var (
	pRegisterHotKey        = user32.NewProc("RegisterHotKey")
	pUnregisterHotKey      = user32.NewProc("UnregisterHotKey")
	pSendMessageTimeoutW   = user32.NewProc("SendMessageTimeoutW")
	pFindWindowW           = user32.NewProc("FindWindowW")
	pSetForegroundWindow   = user32.NewProc("SetForegroundWindow")
	pIsWindowVisible       = user32.NewProc("IsWindowVisible")
	pGetTextExtentPoint32W = gdi32.NewProc("GetTextExtentPoint32W")
	pCreateMutexW          = kernel32.NewProc("CreateMutexW")
	pAttachConsole         = kernel32.NewProc("AttachConsole")
	pSHChangeNotify        = shell32.NewProc("SHChangeNotify")
)

const (
	wmHotKey        = 0x0312
	wmDpiChanged    = 0x02E0
	wmLButtonDblClk = 0x0203
	wmApp           = 0x8000
	wmShow          = wmApp + 1
	wmCapture       = wmApp + 2

	modAlt      = 0x0001
	modControl  = 0x0002
	modShift    = 0x0004
	modWin      = 0x0008
	modNoRepeat = 0x4000

	swHide = 0
	swShow = 5

	vkSpace = 0x20

	spiSetClientAreaAnimation = 0x1043
	spifUpdateIniFile         = 0x01
	spifSendChange            = 0x02

	shcneAssocChanged = 0x08000000
	shcnfIdList       = 0x0000

	smtoAbortIfHung = 0x0002
	hwndBroadcast   = 0xFFFF

	dpiAwarePerMonitorV2 = -4
	pwRenderFullContent  = 2
)

type size struct{ Cx, Cy int32 }

func gw(v int) uintptr { return uintptr(v) }

var pSetBkColor = gdi32.NewProc("SetBkColor")

const wmCreate = 0x0001

const wmGetTextLength = 0x000E

func makeFontPx(face string, px, weight int) uintptr {
	var lf logFontW
	lf.Height = -int32(px)
	lf.Weight = int32(weight)
	lf.CharSet = 1
	lf.Quality = 5
	copy(lf.FaceName[:], u16(face))
	h, _, _ := pCreateFontIndirectW.Call(uintptr(unsafe.Pointer(&lf)))
	return h
}

// systemLangID — LANGID языка интерфейса пользователя.
func systemLangID() uint16 {
	r, _, _ := pGetUserDefaultUILanguage.Call()
	return uint16(r)
}

func broadcastSettingChange(section string) {
	s := u16(section)
	var res uintptr
	pSendMessageTimeoutW.Call(hwndBroadcast, wmSettingChange, 0, uintptr(unsafe.Pointer(&s[0])), smtoAbortIfHung, 1000, uintptr(unsafe.Pointer(&res)))
}
