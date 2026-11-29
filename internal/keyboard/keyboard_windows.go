//go:build windows

package keyboard

import (
	"fmt"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	procSendInput        = user32.NewProc("SendInput")
	procVkKeyScanW       = user32.NewProc("VkKeyScanW")
	procMapVirtualKeyW   = user32.NewProc("MapVirtualKeyW")
	procGetKeyState      = user32.NewProc("GetKeyState")
	procGetCursorPos     = user32.NewProc("GetCursorPos")
	procGetSystemMetrics = user32.NewProc("GetSystemMetrics")
	procOpenClipboard    = user32.NewProc("OpenClipboard")
	procEmptyClipboard   = user32.NewProc("EmptyClipboard")
	procSetClipboardData = user32.NewProc("SetClipboardData")
	procCloseClipboard   = user32.NewProc("CloseClipboard")

	procGlobalAlloc   = kernel32.NewProc("GlobalAlloc")
	procGlobalLock    = kernel32.NewProc("GlobalLock")
	procGlobalUnlock  = kernel32.NewProc("GlobalUnlock")
	procRtlMoveMemory = kernel32.NewProc("RtlMoveMemory")
)

const (
	inputKeyboard = 1

	keyeventfExtendedKey = 0x0001
	keyeventfKeyUp       = 0x0002
	keyeventfUnicode     = 0x0004

	vkBack    = 0x08
	vkTab     = 0x09
	vkReturn  = 0x0D
	vkShift   = 0x10
	vkControl = 0x11
	vkCapital = 0x14
	vkEnd     = 0x23
	vkHome    = 0x24
	vkRight   = 0x27
	vkDown    = 0x28
	vkV       = 0x56

	smCxScreen = 0
	smCyScreen = 1

	cfUnicodeText = 13
	gmemMoveable  = 0x0002
)

type keybdInput struct {
	wVk         uint16
	wScan       uint16
	dwFlags     uint32
	time        uint32
	dwExtraInfo uintptr
}

type inputStruct struct {
	inputType uint32
	_         uint32 // Padding for 64-bit alignment
	ki        keybdInput
	_         [8]byte // Union padding
}

type point struct {
	x int32
	y int32
}

type windowsSimulator struct{}

func newPlatformSimulator() KeySimulator {
	return &windowsSimulator{}
}

func sendInputs(inputs []inputStruct) error {
	if len(inputs) == 0 {
		return nil
	}
	n := uint32(len(inputs))
	cbSize := int32(unsafe.Sizeof(inputs[0]))
	ret, _, err := procSendInput.Call(
		uintptr(n),
		uintptr(unsafe.Pointer(&inputs[0])),
		uintptr(cbSize),
	)
	if ret != uintptr(n) {
		return fmt.Errorf("SendInput failed (sent %d of %d): %v", ret, n, err)
	}
	return nil
}

func mapVKToScan(vk uint16) uint16 {
	scan, _, _ := procMapVirtualKeyW.Call(uintptr(vk), 0)
	return uint16(scan)
}

func (w *windowsSimulator) WriteRune(r rune) error {
	// Prefer real virtual-key + hardware scancode events for BMP characters
	// mapped on the active keyboard layout so remote desktop tools (e.g.
	// Getscreen, RDP, VNC) and browser IDEs handle them reliably.
	if r <= 0xFFFF {
		ret, _, _ := procVkKeyScanW.Call(uintptr(r))
		vkRes := int16(ret)
		if vkRes != -1 {
			vk := uint16(vkRes & 0xFF)
			shiftState := uint16(vkRes>>8) & 0xFF
			if (shiftState & 0x06) == 0 { // No Ctrl/Alt modifiers required
				needShift := (shiftState & 0x01) != 0
				if vk >= 'A' && vk <= 'Z' {
					capState, _, _ := procGetKeyState.Call(uintptr(vkCapital))
					if (capState & 1) != 0 {
						needShift = !needShift
					}
				}

				scan := mapVKToScan(vk)
				shiftScan := mapVKToScan(vkShift)
				var inputs []inputStruct
				if needShift {
					inputs = append(inputs, inputStruct{
						inputType: inputKeyboard,
						ki:        keybdInput{wVk: vkShift, wScan: shiftScan},
					})
				}
				inputs = append(inputs,
					inputStruct{
						inputType: inputKeyboard,
						ki:        keybdInput{wVk: vk, wScan: scan},
					},
					inputStruct{
						inputType: inputKeyboard,
						ki:        keybdInput{wVk: vk, wScan: scan, dwFlags: keyeventfKeyUp},
					},
				)
				if needShift {
					inputs = append(inputs, inputStruct{
						inputType: inputKeyboard,
						ki:        keybdInput{wVk: vkShift, wScan: shiftScan, dwFlags: keyeventfKeyUp},
					})
				}
				return sendInputs(inputs)
			}
		}

		inputs := []inputStruct{
			{
				inputType: inputKeyboard,
				ki: keybdInput{
					wScan:   uint16(r),
					dwFlags: keyeventfUnicode,
				},
			},
			{
				inputType: inputKeyboard,
				ki: keybdInput{
					wScan:   uint16(r),
					dwFlags: keyeventfUnicode | keyeventfKeyUp,
				},
			},
		}
		return sendInputs(inputs)
	}

	// Surrogate pair for runes > 0xFFFF (e.g. emojis)
	r1, r2 := utf16.EncodeRune(r)
	inputs := []inputStruct{
		{
			inputType: inputKeyboard,
			ki: keybdInput{
				wScan:   uint16(r1),
				dwFlags: keyeventfUnicode,
			},
		},
		{
			inputType: inputKeyboard,
			ki: keybdInput{
				wScan:   uint16(r1),
				dwFlags: keyeventfUnicode | keyeventfKeyUp,
			},
		},
		{
			inputType: inputKeyboard,
			ki: keybdInput{
				wScan:   uint16(r2),
				dwFlags: keyeventfUnicode,
			},
		},
		{
			inputType: inputKeyboard,
			ki: keybdInput{
				wScan:   uint16(r2),
				dwFlags: keyeventfUnicode | keyeventfKeyUp,
			},
		},
	}
	return sendInputs(inputs)
}

func (w *windowsSimulator) pressKey(vk uint16, extended bool) error {
	var downFlags uint32
	if extended {
		downFlags = keyeventfExtendedKey
	}
	scan := mapVKToScan(vk)
	inputs := []inputStruct{
		{
			inputType: inputKeyboard,
			ki:        keybdInput{wVk: vk, wScan: scan, dwFlags: downFlags},
		},
		{
			inputType: inputKeyboard,
			ki:        keybdInput{wVk: vk, wScan: scan, dwFlags: downFlags | keyeventfKeyUp},
		},
	}
	return sendInputs(inputs)
}

func (w *windowsSimulator) PressEnter() error {
	return w.pressKey(vkReturn, false)
}

func (w *windowsSimulator) PressTab() error {
	return w.pressKey(vkTab, false)
}

func (w *windowsSimulator) PressBackspace() error {
	return w.pressKey(vkBack, false)
}

func (w *windowsSimulator) PressRight() error {
	return w.pressKey(vkRight, true)
}

func (w *windowsSimulator) PressDown() error {
	return w.pressKey(vkDown, true)
}

func (w *windowsSimulator) PressHome() error {
	return w.pressKey(vkHome, true)
}

func (w *windowsSimulator) PressEnd() error {
	return w.pressKey(vkEnd, true)
}

func (w *windowsSimulator) PasteText(text string) error {
	// 1. Copy text to Windows Clipboard
	if err := setClipboardText(text); err != nil {
		return fmt.Errorf("clipboard copy error: %w", err)
	}

	time.Sleep(20 * time.Millisecond)

	// 2. Trigger Ctrl + V
	ctrlScan := mapVKToScan(vkControl)
	vScan := mapVKToScan(vkV)
	inputs := []inputStruct{
		{
			inputType: inputKeyboard,
			ki:        keybdInput{wVk: vkControl, wScan: ctrlScan},
		},
		{
			inputType: inputKeyboard,
			ki:        keybdInput{wVk: vkV, wScan: vScan},
		},
		{
			inputType: inputKeyboard,
			ki:        keybdInput{wVk: vkV, wScan: vScan, dwFlags: keyeventfKeyUp},
		},
		{
			inputType: inputKeyboard,
			ki:        keybdInput{wVk: vkControl, wScan: ctrlScan, dwFlags: keyeventfKeyUp},
		},
	}
	return sendInputs(inputs)
}

func (w *windowsSimulator) CheckFailsafe() bool {
	var pt point
	ret, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	if ret == 0 {
		return false
	}

	wW, _, _ := procGetSystemMetrics.Call(uintptr(smCxScreen))
	hH, _, _ := procGetSystemMetrics.Call(uintptr(smCyScreen))
	width := int32(wW)
	height := int32(hH)

	const cornerThreshold = 10
	inTopLeft := pt.x <= cornerThreshold && pt.y <= cornerThreshold
	inTopRight := pt.x >= width-cornerThreshold && pt.y <= cornerThreshold
	inBottomLeft := pt.x <= cornerThreshold && pt.y >= height-cornerThreshold
	inBottomRight := pt.x >= width-cornerThreshold && pt.y >= height-cornerThreshold

	return inTopLeft || inTopRight || inBottomLeft || inBottomRight
}

func setClipboardText(text string) error {
	ret, _, _ := procOpenClipboard.Call(0)
	if ret == 0 {
		return fmt.Errorf("failed to open clipboard")
	}
	defer procCloseClipboard.Call()

	procEmptyClipboard.Call()

	utf16Data := utf16.Encode([]rune(text + "\x00"))
	size := uintptr(len(utf16Data) * 2)

	hMem, _, _ := procGlobalAlloc.Call(uintptr(gmemMoveable), size)
	if hMem == 0 {
		return fmt.Errorf("GlobalAlloc failed")
	}

	ptr, _, _ := procGlobalLock.Call(hMem)
	if ptr == 0 {
		return fmt.Errorf("GlobalLock failed")
	}

	procRtlMoveMemory.Call(ptr, uintptr(unsafe.Pointer(&utf16Data[0])), size)
	procGlobalUnlock.Call(hMem)

	res, _, err := procSetClipboardData.Call(uintptr(cfUnicodeText), hMem)
	if res == 0 {
		return fmt.Errorf("SetClipboardData failed: %v", err)
	}
	return nil
}
