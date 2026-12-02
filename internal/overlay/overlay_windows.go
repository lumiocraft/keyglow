//go:build windows

// Package overlay draws the strip of recent key presses on the Windows desktop.
package overlay

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/lumiocraft/keyglow/internal/keys"
	"github.com/lumiocraft/keyglow/internal/migrate"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")

	pRegisterClassEx     = user32.NewProc("RegisterClassExW")
	pCreateWindowEx      = user32.NewProc("CreateWindowExW")
	pDefWindowProc       = user32.NewProc("DefWindowProcW")
	pDestroyWindow       = user32.NewProc("DestroyWindow")
	pGetMessage          = user32.NewProc("GetMessageW")
	pTranslateMessage    = user32.NewProc("TranslateMessage")
	pDispatchMessage     = user32.NewProc("DispatchMessageW")
	pPostQuitMessage     = user32.NewProc("PostQuitMessage")
	pPostMessage         = user32.NewProc("PostMessageW")
	pSetTimer            = user32.NewProc("SetTimer")
	pUpdateLayeredWindow = user32.NewProc("UpdateLayeredWindow")
	pGetDC               = user32.NewProc("GetDC")
	pReleaseDC           = user32.NewProc("ReleaseDC")
	pLoadCursor          = user32.NewProc("LoadCursorW")
	pShowWindow          = user32.NewProc("ShowWindow")
	pSetWindowPos        = user32.NewProc("SetWindowPos")
	pGetCursorPos        = user32.NewProc("GetCursorPos")
	pGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	pGetWindowRect       = user32.NewProc("GetWindowRect")
	pGetClassName        = user32.NewProc("GetClassNameW")
	pIsIconic            = user32.NewProc("IsIconic")
	pCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	pAppendMenu          = user32.NewProc("AppendMenuW")
	pTrackPopupMenu      = user32.NewProc("TrackPopupMenu")
	pDestroyMenu         = user32.NewProc("DestroyMenu")
	pSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	pSystemParametersInf = user32.NewProc("SystemParametersInfoW")
	pSetProcessDPIAware  = user32.NewProc("SetProcessDPIAware")
	pRegisterWindowMsg   = user32.NewProc("RegisterWindowMessageW")
	pCreateIconIndirect  = user32.NewProc("CreateIconIndirect")
	pDestroyIcon         = user32.NewProc("DestroyIcon")

	pCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	pDeleteDC           = gdi32.NewProc("DeleteDC")
	pCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	pSelectObject       = gdi32.NewProc("SelectObject")
	pDeleteObject       = gdi32.NewProc("DeleteObject")
	pCreateBitmap       = gdi32.NewProc("CreateBitmap")

	pGetModuleHandle  = kernel32.NewProc("GetModuleHandleW")
	pGetAsyncKeyState = user32.NewProc("GetAsyncKeyState")
	pCreateMutex      = kernel32.NewProc("CreateMutexW")

	pShellNotifyIcon = shell32.NewProc("Shell_NotifyIconW")
	pShellExecute    = shell32.NewProc("ShellExecuteW")
)

const (
	wmDestroy     = 0x0002
	wmClose       = 0x0010
	wmEndSession  = 0x0016
	wmNcHitTest   = 0x0084
	wmNcLDblClk   = 0x00A3
	wmNcRButtonUp = 0x00A5
	wmCommand     = 0x0111
	wmTimer       = 0x0113
	wmRButtonUp   = 0x0205
	wmApp         = 0x8000
	htCaption     = 2

	wsPopup        = 0x80000000
	wsExLayered    = 0x00080000
	wsExTopmost    = 0x00000008
	wsExToolWindow = 0x00000080
	ulwAlpha       = 2
	acSrcOver      = 0
	acSrcAlpha     = 1
	swShow         = 5
	swpNoSize      = 0x1
	swpNoMove      = 0x2
	swpNoZOrder    = 0x4
	swpNoActivate  = 0x10
	spiGetWorkArea = 0x30
	mfString       = 0
	mfChecked      = 8
	mfGrayed       = 1
	mfSeparator    = 0x800
	mfPopup        = 0x10
	tpmRightButton = 0x2
	tpmReturnCmd   = 0x100
	nimAdd         = 0
	nimDelete      = 2
	nifMessage     = 1
	nifIcon        = 2
	nifTip         = 4

	idPause    = 1
	idAutorun  = 2
	idGitHub   = 3
	idQuit     = 4
	idClip     = 5
	idStats    = 6
	idMask     = 7
	idRound    = 8
	idPalBase  = 40
	idBgBase   = 60
	idSizeBase = 80

	trayMsg     = wmApp + 1
	timerID     = 1
	runKeyPath  = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValue    = "Keyglow"
	oldRunValue = "LumioKeys"
	repoURL     = "https://github.com/lumiocraft/keyglow"
)

var hwndTopmost = ^uintptr(0)

type point struct{ X, Y int32 }
type size struct{ Cx, Cy int32 }
type rect struct{ Left, Top, Right, Bottom int32 }
type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	Private uint32
}
type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}
type blendFunction struct{ BlendOp, BlendFlags, SourceConstantAlpha, AlphaFormat byte }
type bitmapInfoHeader struct {
	Size          uint32
	Width, Height int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPels, YPels  int32
	ClrUsed       uint32
	ClrImportant  uint32
}
type iconInfo struct {
	FIcon          int32
	XHot, YHot     uint32
	MaskBmp, Color uintptr
}
type notifyIconData struct {
	Size            uint32
	Hwnd            uintptr
	ID              uint32
	Flags           uint32
	CallbackMessage uint32
	Icon            uintptr
	Tip             [128]uint16
	State           uint32
	StateMask       uint32
	Info            [256]uint16
	Version         uint32
	InfoTitle       [64]uint16
	InfoFlags       uint32
	GuidItem        windows.GUID
	BalloonIcon     uintptr
}

// Options are the command-line overrides.
type Options struct {
	Palette, Bg string
	Clip, Mask  bool
}

// Config lives in %AppData%\Keyglow\config.json.
type Config struct {
	Palette string `json:"palette,omitempty"`
	Bg      string `json:"bg,omitempty"`
	Size    int    `json:"size,omitempty"` // window width in pixels
	Stats   bool   `json:"stats"`
	Round   bool   `json:"round,omitempty"`
	Mask    bool   `json:"mask,omitempty"`
	Clip    bool   `json:"clip,omitempty"`
	X       int    `json:"x,omitempty"`
	Y       int    `json:"y,omitempty"`
}

var sizes = []struct {
	Name string
	W    int
}{{"Small", 360}, {"Medium", 480}, {"Large", 640}, {"XL", 960}}

var bgNames = []struct{ Key, Name string }{
	{"transparent", "Transparent"}, {"dark", "Dark"}, {"green", "Green screen"}, {"light", "Light"},
}

type app struct {
	version  string
	hwnd     uintptr
	cfg      Config
	model    *keys.Model
	canvas   *keys.Canvas
	w, h     int
	memDC    uintptr
	dib      uintptr
	oldBmp   uintptr
	bits     []byte
	prev     []byte
	last     time.Time
	paused   bool
	icon     uintptr
	taskbar  uint32
	lastTop  time.Time
	frames   int
	down     map[int]bool
	scripted bool // self-test: feed fake presses instead of polling
}

var theApp *app

func cfgPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "Keyglow", "config.json")
}

// oldCfgPath is where versions before the rename kept the settings.
func oldCfgPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "Lumio", "Keys", "config.json")
}

func (a *app) loadConfig() {
	migrateAutorun()
	_, _ = migrate.CopyOnce(oldCfgPath(), cfgPath())
	a.cfg = Config{Palette: "neon", Bg: "transparent", Size: 480, Stats: true}
	if b, err := os.ReadFile(cfgPath()); err == nil {
		_ = json.Unmarshal(b, &a.cfg)
	}
	if a.cfg.Size < 200 || a.cfg.Size > 1920 {
		a.cfg.Size = 480
	}
}

func (a *app) saveConfig() {
	p := cfgPath()
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	b, _ := json.MarshalIndent(a.cfg, "", "  ")
	_ = os.WriteFile(p, b, 0o644)
}

func u16(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }

func (a *app) palIdx() int { return keys.PaletteIndex(a.cfg.Palette) }

func (a *app) bgMode() keys.Background {
	switch a.cfg.Bg {
	case "dark":
		return keys.BgDark
	case "green":
		return keys.BgGreen
	case "light":
		return keys.BgLight
	}
	return keys.BgNone
}

func (a *app) style() keys.Style {
	return keys.Style{Palette: a.palIdx(), Bg: a.bgMode(), Stats: a.cfg.Stats, Round: a.cfg.Round}
}

// Run starts the strip and blocks until the user quits.
func Run(version string, opts Options) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	pSetProcessDPIAware.Call()
	name := u16(`Local\KeyglowSingleton`)
	h, _, err := pCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return fmt.Errorf("mutex: %w", err)
	}
	if err == windows.ERROR_ALREADY_EXISTS {
		return nil
	}

	a := &app{version: version, last: time.Now(), down: map[int]bool{}}
	theApp = a
	a.loadConfig()
	if opts.Palette != "" {
		a.cfg.Palette = opts.Palette
	}
	if opts.Bg != "" {
		a.cfg.Bg = opts.Bg
	}
	if opts.Clip {
		a.cfg.Clip = true
		if opts.Bg == "" && a.cfg.Bg == "transparent" {
			a.cfg.Bg = "dark"
		}
	}
	if opts.Mask {
		a.cfg.Mask = true
	}
	if err := a.init(); err != nil {
		return err
	}
	defer a.shutdown()

	if !a.cfg.Clip {
		a.addTray()
	}
	pSetTimer.Call(a.hwnd, timerID, 16, 0)

	var m msg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	return nil
}

// SelfTest builds the window and runs a few hundred frames on fake presses.
func SelfTest() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pSetProcessDPIAware.Call()

	a := &app{version: "selftest", last: time.Now(), down: map[int]bool{}, scripted: true}
	theApp = a
	a.loadConfig()
	if err := a.init(); err != nil {
		return err
	}
	defer a.shutdown()
	for i := 0; i < 200; i++ {
		if i%10 == 0 {
			a.model.Press("A", true, false)
		}
		if i%10 == 5 {
			a.model.Release("A", true)
		}
		a.step(1.0 / 60)
	}
	if a.frames < 100 {
		return fmt.Errorf("only %d frames drawn", a.frames)
	}
	if a.model.Total != 20 {
		return fmt.Errorf("expected 20 presses, saw %d", a.model.Total)
	}
	if err := writeSnapshot(a); err != nil {
		return err
	}
	return nil
}

func (a *app) init() error {
	a.model = keys.NewModel()
	a.model.Mask = a.cfg.Mask
	a.resizeCanvas()

	inst, _, _ := pGetModuleHandle.Call(0)
	cur, _, _ := pLoadCursor.Call(0, 32649)
	cls := u16("KeyglowWindow")
	wc := wndClassEx{
		Size:      uint32(unsafe.Sizeof(wndClassEx{})),
		WndProc:   syscall.NewCallback(wndProc),
		Instance:  inst,
		Cursor:    cur,
		ClassName: cls,
	}
	if r, _, e := pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return fmt.Errorf("RegisterClassEx: %w", e)
	}
	x, y := a.cfg.X, a.cfg.Y
	if x == 0 && y == 0 {
		wa := a.workArea()
		x = int(wa.X+wa.W/2) - a.w/2
		y = int(wa.Y+wa.H) - a.h - 30
		if y < 0 {
			y = 0
		}
	}
	hwnd, _, e := pCreateWindowEx.Call(
		wsExLayered|wsExTopmost|wsExToolWindow,
		uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16("Keyglow"))), wsPopup,
		uintptr(x), uintptr(y), uintptr(a.w), uintptr(a.h), 0, 0, inst, 0)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowEx: %w", e)
	}
	a.hwnd = hwnd
	a.taskbar = uint32(a.regMsg("TaskbarCreated"))
	a.makeSurface()
	a.draw()
	pShowWindow.Call(hwnd, swShow)
	return nil
}

func (a *app) shutdown() {
	a.saveConfig()
	a.delTray()
	if a.memDC != 0 {
		pSelectObject.Call(a.memDC, a.oldBmp)
		pDeleteObject.Call(a.dib)
		pDeleteDC.Call(a.memDC)
		a.memDC = 0
	}
	if a.hwnd != 0 {
		pDestroyWindow.Call(a.hwnd)
		a.hwnd = 0
	}
}

func (a *app) regMsg(s string) uintptr {
	r, _, _ := pRegisterWindowMsg.Call(uintptr(unsafe.Pointer(u16(s))))
	return r
}

func (a *app) resizeCanvas() {
	a.w = a.cfg.Size
	a.h = a.w / 3
	a.canvas = keys.NewCanvas(a.w, a.h, 2)
}

func (a *app) makeSurface() {
	if a.memDC != 0 {
		pSelectObject.Call(a.memDC, a.oldBmp)
		pDeleteObject.Call(a.dib)
		pDeleteDC.Call(a.memDC)
	}
	screen, _, _ := pGetDC.Call(0)
	a.memDC, _, _ = pCreateCompatibleDC.Call(screen)
	bi := bitmapInfoHeader{Size: 40, Width: int32(a.w), Height: -int32(a.h), Planes: 1, BitCount: 32}
	var p unsafe.Pointer
	a.dib, _, _ = pCreateDIBSection.Call(screen, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&p)), 0, 0)
	pReleaseDC.Call(0, screen)
	a.oldBmp, _, _ = pSelectObject.Call(a.memDC, a.dib)
	n := a.w * a.h * 4
	a.bits = unsafe.Slice((*byte)(p), n)
	a.prev = make([]byte, n)
}

type workRect struct{ X, Y, W, H float64 }

func (a *app) workArea() workRect {
	var wa rect
	pSystemParametersInf.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&wa)), 0)
	if wa.Right-wa.Left < 200 || wa.Bottom-wa.Top < 200 {
		return workRect{0, 0, 1280, 720}
	}
	return workRect{float64(wa.Left), float64(wa.Top), float64(wa.Right - wa.Left), float64(wa.Bottom - wa.Top)}
}

func (a *app) windowPos() (int, int) {
	var r rect
	pGetWindowRect.Call(a.hwnd, uintptr(unsafe.Pointer(&r)))
	return int(r.Left), int(r.Top)
}

// poll asks Windows which of the watched keys are down right now (the same
// call a game uses to read the keyboard) and turns changes into presses.
func (a *app) poll() {
	for _, k := range keys.Table {
		r, _, _ := pGetAsyncKeyState.Call(uintptr(k.VK))
		now := r&0x8000 != 0
		was := a.down[k.VK]
		if now && !was {
			a.model.Press(k.Label, k.Chars, k.Mouse)
		} else if !now && was {
			a.model.Release(k.Label, k.Chars)
		}
		a.down[k.VK] = now
	}
}

func (a *app) step(dt float64) {
	if !a.scripted {
		a.poll()
	}
	a.model.Update(dt)
	a.draw()
	a.frames++
}

func (a *app) tick() {
	now := time.Now()
	dt := now.Sub(a.last).Seconds()
	a.last = now
	if a.paused {
		return
	}
	a.step(dt)
	if now.Sub(a.lastTop) > 3*time.Second {
		a.lastTop = now
		pSetWindowPos.Call(a.hwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoZOrder|swpNoActivate)
	}
}

func (a *app) draw() {
	a.canvas.Clear()
	keys.Draw(a.canvas, a.style(), a.model)
	img := a.canvas.Downsample()
	px := img.Pix
	for i := 0; i+3 < len(px); i += 4 {
		al := uint32(px[i+3])
		if al == 0 {
			a.bits[i], a.bits[i+1], a.bits[i+2], a.bits[i+3] = 0, 0, 0, 0
			continue
		}
		a.bits[i] = byte(uint32(px[i+2]) * al / 255)
		a.bits[i+1] = byte(uint32(px[i+1]) * al / 255)
		a.bits[i+2] = byte(uint32(px[i]) * al / 255)
		a.bits[i+3] = px[i+3]
	}
	if bytes.Equal(a.bits, a.prev) {
		return
	}
	copy(a.prev, a.bits)
	screen, _, _ := pGetDC.Call(0)
	sz := size{int32(a.w), int32(a.h)}
	src := point{}
	bf := blendFunction{BlendOp: acSrcOver, SourceConstantAlpha: 255, AlphaFormat: acSrcAlpha}
	pUpdateLayeredWindow.Call(a.hwnd, screen, 0, uintptr(unsafe.Pointer(&sz)), a.memDC,
		uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&bf)), ulwAlpha)
	pReleaseDC.Call(0, screen)
}

func wndProc(hwnd, m, wParam, lParam uintptr) uintptr {
	a := theApp
	if a != nil {
		switch uint32(m) {
		case wmTimer:
			a.tick()
			return 0
		case wmNcHitTest:
			return htCaption
		case wmNcRButtonUp, wmRButtonUp:
			a.showMenu()
			return 0
		case wmCommand:
			a.command(int(wParam & 0xffff))
			return 0
		case trayMsg:
			if uint32(lParam&0xffff) == wmRButtonUp {
				a.showMenu()
			}
			return 0
		case wmClose, wmEndSession:
			x, y := a.windowPos()
			a.cfg.X, a.cfg.Y = x, y
			a.saveConfig()
			pDestroyWindow.Call(hwnd)
			return 0
		case wmDestroy:
			pPostQuitMessage.Call(0)
			return 0
		}
		if a.taskbar != 0 && uint32(m) == a.taskbar {
			if !a.cfg.Clip {
				a.addTray()
			}
			return 0
		}
	}
	r, _, _ := pDefWindowProc.Call(hwnd, m, wParam, lParam)
	return r
}

func (a *app) autorunOn() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(runValue)
	return err == nil
}

func (a *app) setAutorun(on bool) {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	if on {
		if exe, err := os.Executable(); err == nil {
			_ = k.SetStringValue(runValue, `"`+exe+`"`)
			_ = k.DeleteValue(oldRunValue)
		}
	} else {
		_ = k.DeleteValue(runValue)
		_ = k.DeleteValue(oldRunValue)
	}
}

func (a *app) showMenu() {
	menu, _, _ := pCreatePopupMenu.Call()
	pals, _, _ := pCreatePopupMenu.Call()
	bgs, _, _ := pCreatePopupMenu.Call()
	sizeMenu, _, _ := pCreatePopupMenu.Call()
	add := func(m uintptr, flags uintptr, id uintptr, text string) {
		pAppendMenu.Call(m, flags, id, uintptr(unsafe.Pointer(u16(text))))
	}
	chk := func(on bool) uintptr {
		if on {
			return mfString | mfChecked
		}
		return mfString
	}
	add(menu, mfString|mfGrayed, 0, "Keyglow "+a.version)
	add(menu, mfSeparator, 0, "")
	for i, p := range keys.Palettes {
		add(pals, chk(i == a.palIdx()), uintptr(idPalBase+i), p.Name)
	}
	add(menu, mfPopup, pals, "Colors")
	for i, b := range bgNames {
		add(bgs, chk(b.Key == a.cfg.Bg), uintptr(idBgBase+i), b.Name)
	}
	add(menu, mfPopup, bgs, "Background")
	for i, s := range sizes {
		add(sizeMenu, chk(s.W == a.cfg.Size), uintptr(idSizeBase+i), s.Name)
	}
	add(menu, mfPopup, sizeMenu, "Size")
	add(menu, chk(a.cfg.Clip), idClip, "Clip mode (no tray icon, solid background)")
	add(menu, chk(a.cfg.Stats), idStats, "Combo and WPM")
	add(menu, chk(a.cfg.Mask), idMask, "Hide letters and digits (shows *)")
	add(menu, chk(a.cfg.Round), idRound, "Round keys")
	add(menu, chk(a.paused), idPause, "Pause (stops reading keys)")
	add(menu, mfSeparator, 0, "")
	add(menu, chk(a.autorunOn()), idAutorun, "Start with Windows")
	add(menu, mfString, idGitHub, "Keyglow on GitHub")
	add(menu, mfSeparator, 0, "")
	add(menu, mfString, idQuit, "Quit")

	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(a.hwnd)
	cmd, _, _ := pTrackPopupMenu.Call(menu, tpmRightButton|tpmReturnCmd, uintptr(pt.X), uintptr(pt.Y), 0, a.hwnd, 0)
	pPostMessage.Call(a.hwnd, 0, 0, 0)
	pDestroyMenu.Call(menu)
	if cmd != 0 {
		a.command(int(cmd))
	}
}

func (a *app) command(id int) {
	switch {
	case id == idPause:
		a.paused = !a.paused
		if a.paused {
			a.model.Caps = nil
		}
	case id == idAutorun:
		a.setAutorun(!a.autorunOn())
	case id == idGitHub:
		pShellExecute.Call(0, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(repoURL))), 0, 0, 1)
	case id == idQuit:
		pPostMessage.Call(a.hwnd, wmClose, 0, 0)
	case id == idStats:
		a.cfg.Stats = !a.cfg.Stats
	case id == idMask:
		a.cfg.Mask = !a.cfg.Mask
		a.model.Mask = a.cfg.Mask
		a.model.Caps = nil
	case id == idRound:
		a.cfg.Round = !a.cfg.Round
	case id == idClip:
		a.cfg.Clip = !a.cfg.Clip
		if a.cfg.Clip {
			if a.cfg.Bg == "transparent" {
				a.cfg.Bg = "dark"
			}
			a.delTray()
		} else {
			a.addTray()
		}
	case id >= idPalBase && id < idPalBase+len(keys.Palettes):
		a.cfg.Palette = keys.Palettes[id-idPalBase].Key
	case id >= idBgBase && id < idBgBase+len(bgNames):
		a.cfg.Bg = bgNames[id-idBgBase].Key
	case id >= idSizeBase && id < idSizeBase+len(sizes):
		a.cfg.Size = sizes[id-idSizeBase].W
		x, y := a.windowPos()
		a.resizeCanvas()
		a.makeSurface()
		pSetWindowPos.Call(a.hwnd, hwndTopmost, uintptr(x), uintptr(y), uintptr(a.w), uintptr(a.h), swpNoActivate)
	}
	a.saveConfig()
	a.draw()
}

func (a *app) trayData() notifyIconData {
	nd := notifyIconData{Hwnd: a.hwnd, ID: 1, Flags: nifMessage | nifIcon | nifTip, CallbackMessage: trayMsg, Icon: a.icon}
	nd.Size = uint32(unsafe.Sizeof(nd))
	tip, _ := windows.UTF16FromString("Keyglow")
	copy(nd.Tip[:], tip)
	return nd
}

func (a *app) addTray() {
	if a.icon == 0 {
		a.icon = makeIcon(iconImage(32))
	}
	nd := a.trayData()
	pShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&nd)))
}

func (a *app) delTray() {
	nd := a.trayData()
	pShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&nd)))
	if a.icon != 0 {
		pDestroyIcon.Call(a.icon)
		a.icon = 0
	}
}

func iconImage(px int) *image.NRGBA {
	c := keys.NewCanvas(px, px, 3)
	pal := keys.Palettes[0]
	f := float64(px)
	c.Circle(f/2, f/2, f*0.46, pal.A)
	c.Circle(f/2, f/2, f*0.38, pal.Core)
	c.Circle(f/2, f/2, f*0.14, pal.Hi)
	return c.Downsample()
}

func makeIcon(img *image.NRGBA) uintptr {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	screen, _, _ := pGetDC.Call(0)
	defer pReleaseDC.Call(0, screen)
	bi := bitmapInfoHeader{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}
	var pp unsafe.Pointer
	colr, _, _ := pCreateDIBSection.Call(screen, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&pp)), 0, 0)
	if colr == 0 {
		return 0
	}
	bits := unsafe.Slice((*byte)(pp), w*h*4)
	px := img.Pix
	for i := 0; i+3 < len(px); i += 4 {
		al := uint32(px[i+3])
		bits[i] = byte(uint32(px[i+2]) * al / 255)
		bits[i+1] = byte(uint32(px[i+1]) * al / 255)
		bits[i+2] = byte(uint32(px[i]) * al / 255)
		bits[i+3] = px[i+3]
	}
	mask, _, _ := pCreateBitmap.Call(uintptr(w), uintptr(h), 1, 1, 0)
	ii := iconInfo{FIcon: 1, MaskBmp: mask, Color: colr}
	icon, _, _ := pCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	pDeleteObject.Call(colr)
	pDeleteObject.Call(mask)
	return icon
}

// migrateAutorun copies the startup entry of older versions (the old value
// name) to the new name once. It never overwrites the new value and leaves
// the old one in place; switching Start with Windows off or on removes it.
func migrateAutorun() {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	_, _ = migrate.CopyValueOnce(
		func(n string) (string, bool) { v, _, err := k.GetStringValue(n); return v, err == nil },
		func(n, v string) error { return k.SetStringValue(n, v) },
		oldRunValue, runValue)
}
