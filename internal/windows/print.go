package windows

import (
	"errors"
	"unsafe"

	"github.com/egoist/mygo/internal/platform"
)

// Silent printing: ICoreWebView2_16::Print (SDK 1.0.1518.46) with the
// settings of ICoreWebView2Environment6::CreatePrintSettings.
const (
	wv16Print                 = 113
	env6CreatePrintSettings   = 14
	psPutPageWidth            = 8
	psPutPageHeight           = 10
	psPutMarginTop            = 12
	psPutMarginBottom         = 14
	psPutMarginLeft           = 16
	psPutMarginRight          = 18
	psPutShouldPrintBackgrnds = 20
	psPutHeaderAndFooter      = 24
	ps2PutCopies              = 34
	ps2PutColorMode           = 38
	ps2PutMediaSize           = 42
	ps2PutPrinterName         = 44

	printMediaSizeCustom = 1 // COREWEBVIEW2_PRINT_MEDIA_SIZE_CUSTOM
	printColorGrayscale  = 1 // COREWEBVIEW2_PRINT_COLOR_MODE_GRAYSCALE
	printStatusNoPrinter = 1 // COREWEBVIEW2_PRINT_STATUS_PRINTER_UNAVAILABLE
)

var (
	iidICoreWebView2_16            = guid("0eb34dc9-9f91-41e1-8639-95cd5943906b")
	iidICoreWebView2Environment6   = guid("e59ee362-acbd-4857-9a8e-d3644d9459a9")
	iidICoreWebView2PrintSettings2 = guid("ca7f0e1f-3484-41d1-8c1a-65cd44a63f8d")
	errPrinterUnavailable          = errors.New("mygo: the printer is unavailable")
	errPrintFailed                 = errors.New("mygo: printing failed")
	errSilentPrintingUnsupported   = errors.New("mygo: this WebView2 Runtime cannot print without a dialog")
)

func (w *window) PrintSilently(o platform.PrintOptions, cb func(error)) {
	w.withWebViewOr(func() {
		if err := w.printSilently(o, cb); err != nil {
			cb(err)
		}
	}, cb)
}

// printSilently starts the job; once it returns nil, the completion handler calls cb.
func (w *window) printSilently(o platform.PrintOptions, cb func(error)) error {
	wv16 := queryInterface(w.webview, &iidICoreWebView2_16)
	env6 := queryInterface(w.b.env, &iidICoreWebView2Environment6)
	defer release(wv16)
	defer release(env6)
	if wv16 == 0 || env6 == 0 {
		return errSilentPrintingUnsupported
	}
	var settings uintptr
	if hr := comCall(env6, env6CreatePrintSettings, uintptr(unsafe.Pointer(&settings))); failed(hr) {
		return hresultError("creating print settings", hr)
	}
	defer release(settings)
	settings2 := queryInterface(settings, &iidICoreWebView2PrintSettings2)
	defer release(settings2)
	if settings2 == 0 {
		return errSilentPrintingUnsupported
	}

	if o.PageWidth > 0 && o.PageHeight > 0 {
		// The page size applies only to a custom media size.
		comCall(settings2, ps2PutMediaSize, printMediaSizeCustom)
		comCallFloat(settings, psPutPageWidth, o.PageWidth)
		comCallFloat(settings, psPutPageHeight, o.PageHeight)
	}
	comCallFloat(settings, psPutMarginTop, o.MarginTop)
	comCallFloat(settings, psPutMarginBottom, o.MarginBottom)
	comCallFloat(settings, psPutMarginLeft, o.MarginLeft)
	comCallFloat(settings, psPutMarginRight, o.MarginRight)
	comCall(settings, psPutShouldPrintBackgrnds, boolArg(o.Background))
	comCall(settings, psPutHeaderAndFooter, 0)
	if o.Copies > 0 {
		comCall(settings2, ps2PutCopies, uintptr(o.Copies))
	}
	if o.Grayscale {
		comCall(settings2, ps2PutColorMode, printColorGrayscale)
	}
	if o.Printer != "" {
		if hr := comCall(settings2, ps2PutPrinterName, uintptr(unsafe.Pointer(u16(o.Printer)))); failed(hr) {
			return hresultError("choosing the printer", hr)
		}
	}

	hr := withHandler(func(hr, status uintptr) {
		switch {
		case failed(hr):
			cb(hresultError("printing", hr))
		case status == printStatusNoPrinter:
			cb(errPrinterUnavailable)
		case status != 0:
			cb(errPrintFailed)
		default:
			cb(nil)
		}
	}, func(h uintptr) uintptr { return comCall(wv16, wv16Print, settings, h) })
	if failed(hr) {
		return hresultError("printing", hr)
	}
	return nil
}
