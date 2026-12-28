package main

import (
	w "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

var user = syscall.NewLazyDLL("user32.dll")

func str(s string) *uint16 { v, _ := syscall.UTF16PtrFromString(s); return v }
func message(s string, options uintptr) uintptr {
	ret, _, _ := user.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(str(s))), uintptr(unsafe.Pointer(str("Nightfall"))), options)
	return ret
}
func glass(hwnd uintptr, on bool) bool {
	const layered = 0x80000
	index := ^uintptr(19)
	style, _, _ := user.NewProc("GetWindowLongPtrW").Call(hwnd, index)
	set := user.NewProc("SetWindowLongPtrW")
	if !on && style&layered == 0 {
		return true
	}
	alpha := uintptr(255)
	if on {
		alpha = 235
		set.Call(hwnd, index, style|layered)
	}
	ok, _, _ := user.NewProc("SetLayeredWindowAttributes").Call(hwnd, 0, alpha, 2)
	if !on || ok == 0 {
		set.Call(hwnd, index, style&^layered)
		user.NewProc("RedrawWindow").Call(hwnd, 0, 0, 0x585)
	}
	return ok != 0
}
func main() {
	runtime.LockOSThread()
	d, err := os.UserCacheDir()
	if err != nil {
		message("Cannot open the Windows profile.", 16)
		return
	}
	d = filepath.Join(d, "Nightfall", "Public")
	if version, e := webviewloader.GetInstalledVersion(); e != nil || version == "" {
		if message("Nightfall needs Microsoft Edge WebView2 Runtime. Open the Microsoft download page? Install the Evergreen Runtime, then launch Nightfall again.", 0x24) == 6 {
			syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(str("open"))), uintptr(unsafe.Pointer(str("https://developer.microsoft.com/microsoft-edge/webview2/"))), 0, 0, 1)
		}
		return
	}
	f, err := install(d)
	if err != nil {
		message("Could not prepare the offline guide.\n"+err.Error(), 16)
		return
	}
	var area struct{ L, T, R, B int32 }
	width, height := uint(1440), uint(960)
	if ok, _, _ := user.NewProc("SystemParametersInfoW").Call(48, 0, uintptr(unsafe.Pointer(&area)), 0); ok != 0 {
		width = min(width, uint(area.R-area.L)*94/100)
		height = min(height, uint(area.B-area.T)*92/100)
	}
	v := w.NewWithOptions(w.WebViewOptions{AutoFocus: true, DataPath: filepath.Join(d, "WebView2"), WindowOptions: w.WindowOptions{Title: "Nightfall  •  The Hunter’s Compendium", Width: width, Height: height, Center: true, IconId: 2}})
	if v == nil {
		message("Nightfall could not start. Please repair Microsoft Edge WebView2 Runtime.", 16)
		return
	}
	defer v.Destroy()
	v.SetSize(720, 480, w.HintMin)
	hwnd := uintptr(v.Window())
	titleTheme(hwnd, true)
	_ = v.Bind("nightfallTheme", func(dark bool) { titleTheme(hwnd, dark) })
	if e := v.Bind("nightfallGlass", func(enabled bool) bool { return glass(hwnd, enabled) }); e != nil {
		message("Could not enable window transparency.", 48)
	}
	u := url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(f)}
	v.Navigate(u.String())
	v.Run()
}

func titleTheme(hwnd uintptr, dark bool) {
	set := syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	if set.Find() != nil {
		return
	}
	apply := func(attr uintptr, value uint32) bool {
		hr, _, _ := set.Call(hwnd, attr, uintptr(unsafe.Pointer(&value)), 4)
		return hr == 0
	}
	var high struct {
		Size, Flags uint32
		Scheme      uintptr
	}
	high.Size = uint32(unsafe.Sizeof(high))
	user.NewProc("SystemParametersInfoW").Call(0x0042, uintptr(high.Size), uintptr(unsafe.Pointer(&high)), 0)
	if high.Flags&1 != 0 {
		return
	}
	mode, caption, text := uint32(1), uint32(0x171310), uint32(0xedf1f1)
	if !dark {
		mode, caption, text = 0, 0xe9eceb, 0x2a2317
	}
	if !apply(20, mode) {
		apply(19, mode)
	}
	apply(35, caption)
	apply(36, text)
	apply(34, caption)
}
