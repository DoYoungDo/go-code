package main

import (
	"fmt"
	"log"
	"os"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// app is the state the window shows, in signals: the elements that show
// them change as they do.
type app struct {
	name  *ui.Signal[string]
	count *ui.Signal[int]
}

func newApp() *app { return &app{name: ui.NewSignal(""), count: ui.NewSignal(0)} }

var (
	page  = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(0), s.Padding(0))
	title = s.Of(s.FontSize(26), s.FontWeight(s.Bold))
	muted = s.TextColor(s.Palette.TextMuted)
)

// view makes the window's interface. It runs once, as the window opens.
func (a *app) view() {
	mailbox := ui.NewSignal("inbox")
	unread := ui.NewSignal(3)

	text, _ := os.ReadFile("/Volumes/Nas/projects-work/HBuilderX/HBuilder/workbenchwindow.cpp")
	buf := editor.NewBuffer(string(text))
	buf.SetLanguage(editor.LanguageNamed("cpp"))
	st := &editor.State{Buffer: buf}

	ui.Column().Style(page).Children(func() {
		ui.Row().Style(page).Children(func() {
			ui.Sidebar(mailbox, func() {}).
				Style(s.Width(50), s.Height(s.Fill)).
				Children(func() {
					ui.SidebarItem("inbox", nil, "Inbox").
						Children(func() {
							ui.Show(func() bool { return unread.Get() > 0 }, func() {
								ui.Badge(func() string { return fmt.Sprint(unread.Get()) })
							})
						})
					ui.SidebarItem("sent", nil, "Sent")
				})

			ui.ZStack().Style(page, s.Height(s.Fill)).Children(func() {
				editor.View(st).Style(s.Width(s.Fill), s.Height(s.Fill))
				editor.Minimap(st).Style(s.Position(s.Absolute), s.Top(0), s.Height(s.Fill), s.Right(10))
			})

		})
		ui.Box().Style(s.Height(20), s.Background(s.RGB(110, 152, 233)))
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
