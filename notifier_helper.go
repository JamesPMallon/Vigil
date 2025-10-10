//go:build windows

package main

import (
	"fmt"
	"os"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	shell32              = syscall.NewLazyDLL("shell32.dll")
	shell_NotifyIconW    = shell32.NewProc("Shell_NotifyIconW")
	loadIconW            = user32.NewProc("LoadIconW")
	loadImageW           = user32.NewProc("LoadImageW")
	createWindowExW      = user32.NewProc("CreateWindowExW")
	defWindowProcW       = user32.NewProc("DefWindowProcW")
	postQuitMessage      = user32.NewProc("PostQuitMessage")
	registerClassExW     = user32.NewProc("RegisterClassExW")
	getMessageW          = user32.NewProc("GetMessageW")
	translateMessage     = user32.NewProc("TranslateMessage")
	dispatchMessageW     = user32.NewProc("DispatchMessageW")
	postMessageW         = user32.NewProc("PostMessageW")
)

const (
	NIM_ADD        = 0x00000000
	NIM_DELETE     = 0x00000002
	NIF_MESSAGE    = 0x00000001
	NIF_ICON       = 0x00000002
	NIF_TIP        = 0x00000004
	NIF_INFO       = 0x00000010
	NIIF_ERROR     = 0x00000003
	NIIF_WARNING   = 0x00000002
	NIIF_INFO      = 0x00000001
	NIIF_USER      = 0x00000004
	WM_USER        = 0x0400
	WM_APP         = 0x8000
	IDI_ERROR      = 32513
	IDI_WARNING    = 32515
	IDI_QUESTION   = 32514
	IDI_ASTERISK   = 32516
	IMAGE_ICON     = 1
	LR_SHARED      = 0x00008000
)

type NOTIFYICONDATA struct {
	CbSize           uint32
	HWnd             syscall.Handle
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            syscall.Handle
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         [16]byte
	HBalloonIcon     syscall.Handle
}

func showNotificationDirect(title, message, iconType string) error {
	var iconID uintptr
	var infoFlags uint32

	switch iconType {
	case "Error":
		iconID = IDI_ERROR
		infoFlags = NIIF_ERROR
	case "Warning":
		iconID = IDI_WARNING
		infoFlags = NIIF_WARNING
	case "Asterisk":
		iconID = IDI_ASTERISK
		infoFlags = NIIF_INFO
	default:
		iconID = IDI_ASTERISK
		infoFlags = NIIF_INFO
	}

	hwnd, _, _ := createWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr("STATIC"))),
		uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr("Vigil"))),
		0,
		0, 0, 0, 0,
		0, 0, 0, 0,
	)

	hicon, _, _ := loadImageW.Call(
		0,
		iconID,
		IMAGE_ICON,
		0,
		0,
		LR_SHARED,
	)

	nid := NOTIFYICONDATA{
		CbSize:           uint32(unsafe.Sizeof(NOTIFYICONDATA{})),
		HWnd:             syscall.Handle(hwnd),
		UID:              1,
		UFlags:           NIF_ICON | NIF_TIP | NIF_INFO,
		UCallbackMessage: WM_APP + 1,
		HIcon:            syscall.Handle(hicon),
		DwInfoFlags:      infoFlags,
	}

	copy(nid.SzTip[:], syscall.StringToUTF16("Vigil"))
	copy(nid.SzInfoTitle[:], syscall.StringToUTF16(title))
	copy(nid.SzInfo[:], syscall.StringToUTF16(message))

	ret, _, _ := shell_NotifyIconW.Call(
		NIM_ADD,
		uintptr(unsafe.Pointer(&nid)),
	)

	if ret == 0 {
		return fmt.Errorf("failed to show notification")
	}

	time.Sleep(30 * time.Second)

	shell_NotifyIconW.Call(
		NIM_DELETE,
		uintptr(unsafe.Pointer(&nid)),
	)

	return nil
}

func runNotificationHelper() {
	if len(os.Args) < 4 {
		return
	}

	title := os.Args[1]
	message := os.Args[2]
	iconType := os.Args[3]

	showNotificationDirect(title, message, iconType)
}
