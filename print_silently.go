package mygo

import (
	"errors"

	"github.com/egoist/mygo/internal/platform"
)

// PrintOptions configures Page.PrintSilently.
type PrintOptions struct {
	// Printer is the name of an installed printer; empty is the system's
	// default printer.
	Printer string
	// PageSize is the size of the paper in inches; the zero value keeps
	// the printer's.
	PageSize PageSize
	// Margins surround the content of every page; nil means none.
	Margins *Margins
	// Background prints background colors and images.
	Background bool
	// Grayscale prints in shades of gray.
	Grayscale bool
	// Copies is the number of copies; 0 means 1.
	Copies int
}

// PrintSilently prints the page on a printer without showing the print
// dialog, and returns once the printer has the job. Windows only (WebView2
// Runtime 1.0.1518.46 or later); other platforms report
// errors.ErrUnsupported.
func (p *Page) PrintSilently(opts PrintOptions) error {
	if p.w.content {
		return errNoPage
	}
	m := Margins{}
	if opts.Margins != nil {
		m = *opts.Margins
	}
	printOpts := platform.PrintOptions{
		Printer:   opts.Printer,
		PageWidth: opts.PageSize.Width, PageHeight: opts.PageSize.Height,
		MarginTop: m.Top, MarginRight: m.Right, MarginBottom: m.Bottom, MarginLeft: m.Left,
		Background: opts.Background, Grayscale: opts.Grayscale, Copies: opts.Copies,
	}
	ch := make(chan error, 1)
	p.w.do(func(n platform.Window) {
		printer, ok := n.(platform.SilentPrinter)
		if !ok {
			deliver(ch, error(errors.ErrUnsupported))
			return
		}
		printer.PrintSilently(printOpts, func(err error) { deliver(ch, err) })
	})
	if p.w.IsDestroyed() {
		return errDestroyed
	}
	return await(ch)
}
