package main

import (
	"embed"
	"io/fs"
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

//go:embed all:dist
var dist embed.FS

func main() {
	mygo.App.SetDMABUFRenderer(mygo.DMABUFRendererOn)
	web, err := fs.Sub(dist, "dist")
	if err != nil {
		log.Fatal(err)
	}
	mygo.SetFrontend(web)

	webView := ui.NewSignal[*mygo.WebView](nil)
	view := func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Dynamic(func() {
				if v := webView.Get(); v != nil {
					ui.WebView(v).Style(s.Width(s.Fill), s.Height(s.Fill))
				}
			})
		})
	}

	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:           "mygo issue 4100 webview canvas",
			Frameless:       true,
			BackgroundColor: "#121212",
			Content:         ui.View(view),
		})
		v, err := win.NewWebView(mygo.WebViewOptions{
			BackgroundColor: "#121212",
			Page:            mygo.PageOptions{BackgroundThrottling: mygo.ThrottlingOff},
		})
		if err != nil {
			log.Fatal(err)
		}
		if err := v.Page().LoadURL("/canvas"); err != nil {
			log.Fatal(err)
		}
		webView.Set(v)
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
