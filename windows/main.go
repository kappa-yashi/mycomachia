//go:build windows

// Mycomachia for Windows: one window around the game page, which travels inside the program.
// It shows the page with WebView2, the web view that comes with Windows, and opens no connections of its own.
package main

import (
	"bytes"
	_ "embed"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

// Built by web/build.py and copied here.
//
//go:embed Mycomachia.html
var page []byte

const getWebView = "https://developer.microsoft.com/microsoft-edge/webview2/"

var (
	user32            = windows.NewLazySystemDLL("user32.dll")
	showWindow        = user32.NewProc("ShowWindow")
	getWindowLong     = user32.NewProc("GetWindowLongPtrW")
	setWindowLong     = user32.NewProc("SetWindowLongPtrW")
	setWindowPos      = user32.NewProc("SetWindowPos")
	getPlacement      = user32.NewProc("GetWindowPlacement")
	setPlacement      = user32.NewProc("SetWindowPlacement")
	monitorFromWindow = user32.NewProc("MonitorFromWindow")
	getMonitorInfo    = user32.NewProc("GetMonitorInfoW")
	postMessage       = user32.NewProc("PostMessageW")
)

type placement struct {
	size, flags, show uint32
	min, max          [2]int32
	normal            [4]int32
}

type monitor struct {
	size       uint32
	full, work [4]int32
	flags      uint32
}

func init() { runtime.LockOSThread() }

func message(text string, kind uint32) int32 {
	t, _ := windows.UTF16PtrFromString(text)
	c, _ := windows.UTF16PtrFromString("Mycomachia")
	r, _ := windows.MessageBox(0, t, c, kind)
	return r
}

func fail(text string) {
	log.Print(text)
	message(text, windows.MB_OK|windows.MB_ICONERROR)
	os.Exit(1)
}

func main() {
	base, err := os.UserCacheDir() // %LocalAppData%
	if err != nil {
		fail("Windows did not give a folder for the saved game.")
	}
	dir := filepath.Join(base, "kappa.yashi", "Mycomachia")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail("The folder for the saved game could not be made:\n" + dir)
	}
	if f, err := os.Create(filepath.Join(dir, "log.txt")); err == nil {
		log.SetOutput(f)
	}

	if v, err := webviewloader.GetInstalledVersion(); err != nil || v == "" {
		log.Print("no WebView2: ", err)
		if message("Mycomachia needs Microsoft Edge WebView2, which is missing from this computer.\n\nOpen Microsoft's download page?", windows.MB_YESNO|windows.MB_ICONINFORMATION) == 6 {
			verb, _ := windows.UTF16PtrFromString("open")
			link, _ := windows.UTF16PtrFromString(getWebView)
			_ = windows.ShellExecute(0, verb, link, nil, nil, windows.SW_SHOWNORMAL)
		}
		return
	} else {
		log.Print("WebView2 ", v)
	}

	file := filepath.Join(dir, "Mycomachia.html")
	if old, err := os.ReadFile(file); err != nil || !bytes.Equal(old, page) {
		if err := os.WriteFile(file, page, 0o644); err != nil {
			fail("The game could not be written to:\n" + file)
		}
	}

	// music may start with the menu, and the window is dark before the page is there
	os.Setenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS", "--autoplay-policy=no-user-gesture-required")
	os.Setenv("WEBVIEW2_DEFAULT_BACKGROUND_COLOR", "FF120F1C")

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:      filepath.Join(dir, "data"),
		AutoFocus:     true,
		WindowOptions: webview2.WindowOptions{Title: "Mycomachia", Width: 1280, Height: 800, IconId: 1},
	})
	if w == nil {
		fail("The game window did not open. See:\n" + filepath.Join(dir, "log.txt"))
	}
	defer w.Destroy()
	hwnd := uintptr(w.Window())
	w.SetSize(480, 560, webview2.HintMin)
	showWindow.Call(hwnd, windows.SW_SHOWMAXIMIZED)

	var before placement
	var style uintptr
	full := false
	const (
		styleIndex = ^uintptr(15) // GWL_STYLE, -16
		frame      = 0x00CF0000   // WS_OVERLAPPEDWINDOW
		changed    = 0x0020 | 0x0200
	)
	// Quit in the menu does what the window's own X does
	_ = w.Bind("hostQuit", func() { postMessage.Call(hwnd, 0x0010, 0, 0) })
	_ = w.Bind("hostFull", func() {
		w.Dispatch(func() {
			if full {
				full = false
				setWindowLong.Call(hwnd, styleIndex, style)
				setPlacement.Call(hwnd, uintptr(unsafe.Pointer(&before)))
				setWindowPos.Call(hwnd, 0, 0, 0, 0, 0, changed|0x0001|0x0002|0x0004)
				return
			}
			m := monitor{size: uint32(unsafe.Sizeof(monitor{}))}
			before.size = uint32(unsafe.Sizeof(before))
			h, _, _ := monitorFromWindow.Call(hwnd, 2)
			a, _, _ := getPlacement.Call(hwnd, uintptr(unsafe.Pointer(&before)))
			b, _, _ := getMonitorInfo.Call(h, uintptr(unsafe.Pointer(&m)))
			if a == 0 || b == 0 {
				return
			}
			full = true
			style, _, _ = getWindowLong.Call(hwnd, styleIndex)
			setWindowLong.Call(hwnd, styleIndex, style&^frame)
			setWindowPos.Call(hwnd, 0, uintptr(m.full[0]), uintptr(m.full[1]), uintptr(m.full[2]-m.full[0]), uintptr(m.full[3]-m.full[1]), changed)
		})
	})
	// Ctrl and the wheel would resize the page
	w.Init(`addEventListener('wheel',e=>{if(e.ctrlKey)e.preventDefault()},{passive:false,capture:true})`)

	w.Navigate((&url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(file)}).String())
	w.Run()
}
