package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// app is the state the window shows, in signals: the elements that show
// them change as they do.
type app struct {
	name  *ui.Signal[string]
	count *ui.Signal[int]
}

func newApp() *app { return &app{name: ui.NewSignal(""), count: ui.NewSignal(0)} }

var (
	page  = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(16), s.Padding(24))
	title = s.Of(s.FontSize(26), s.FontWeight(s.Bold))
	muted = s.TextColor(s.Palette.TextMuted)
)

// view makes the window's interface. It runs once, as the window opens.
func (a *app) view() {
	bold := ui.NewSignal(false)
	italic := ui.NewSignal(false)
	toggled := s.Checked(s.Background(s.Palette.Accent.Alpha(0.18)))

	ui.Column().Style(page).Children(func() {
		ui.Row().Style(page).Children(func() {
			ui.ButtonBase().Group().Children(func() {
				ui.Button("Bold").Style(toggled).Checked(bold).OnClick(func() { bold.Set(!bold.Peek()) })
				ui.Button("Italic").Style(toggled).Checked(italic).OnClick(func() { italic.Set(!italic.Peek()) })
			})
		})
	})
}

func main() {
	a := newApp()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "go-code",
			Width:     1300,
			Height:    800,
			MinWidth:  400,
			MinHeight: 270,
			// Opens where the user left it last time.
			StateKey: "main",
			// The window shows the interface MyGo draws, not a web page.
			Content: ui.View(a.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
