package browse

import (
	"log"

	"github.com/DoYoungDo/go-code/internal/app"
	"github.com/DoYoungDo/go-code/internal/icons"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/terminal"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type WorkbenchWindow struct {
	w *mygo.Window

	app *app.App

	sig_activeBarDirection *ui.Signal[ActiveBarDirection]
	sig_activeBarHide      *ui.Signal[bool]
	memo_activeBarHide     *ui.Memo[bool]

	sig_toolBarHide    *ui.Signal[bool]
	memo_toolBarHide   *ui.Memo[bool]
	sig_statusBarHide  *ui.Signal[bool]
	memo_statusBarHide *ui.Memo[bool]

	sig_leftPanelHide    *ui.Signal[bool]
	memo_leftPanelHide   *ui.Memo[bool]
	sig_rightPanelHide   *ui.Signal[bool]
	memo_rightPanelHide  *ui.Memo[bool]
	sig_bottomPanelHide  *ui.Signal[bool]
	memo_bottomPanelHide *ui.Memo[bool]

	memo_activeBarDirection *ui.Memo[ActiveBarDirection]

	sig_leftSplit   *ui.Signal[float32]
	memo_leftSplit  *ui.Memo[float32]
	sig_rightSplit  *ui.Signal[float32]
	memo_rightSplit *ui.Memo[float32]
	sig_midSplit    *ui.Signal[float32]
	memo_midSplit   *ui.Memo[float32]
}

type ActiveBarDirection = string

const (
	ABD_Default        ActiveBarDirection = "default"
	ABD_Default_Top    ActiveBarDirection = "left-top"
	ABD_Default_Bottom ActiveBarDirection = "left-bottom"
	ABD_Right          ActiveBarDirection = "right"
	ABD_Right_Top      ActiveBarDirection = "right-top"
	ABD_Right_Bottom   ActiveBarDirection = "right-bottom"
)

const (
	ToolBarHeight             = 30
	StatusBarHeight           = 20
	VerticalActiveBarWidth    = 46
	HorizontalActiveBarHeight = 30
)

var (
	CommonStyle  = s.Of(s.Width(s.Fill), s.Height(s.Fill) /* , s.Background(s.RGB(158, 233, 53)) */)
	ToolBarStyle = s.Of(s.Width(s.Fill), s.Height(ToolBarHeight),
		s.MinHeight(ToolBarHeight), s.MaxHeight(ToolBarHeight),
		s.Background(s.RGB(186, 208, 161)),
	)

	StatusBarStyle = s.Of(s.Width(s.Fill), s.Height(StatusBarHeight),
		s.MinHeight(StatusBarHeight), s.MaxHeight(StatusBarHeight),
		s.Background(s.RGB(186, 208, 161)),
	)
)

func newWorkBench(a *app.App) *WorkbenchWindow {
	workbench := &WorkbenchWindow{
		app:                    a,
		sig_activeBarDirection: ui.NewSignal(ABD_Default),
		sig_activeBarHide:      ui.NewSignal(false),

		sig_toolBarHide:   ui.NewSignal(false),
		sig_statusBarHide: ui.NewSignal(false),

		sig_leftPanelHide:   ui.NewSignal(false),
		sig_rightPanelHide:  ui.NewSignal(true),
		sig_bottomPanelHide: ui.NewSignal(true),

		sig_leftSplit:  ui.NewSignal[float32](220),
		sig_rightSplit: ui.NewSignal[float32](220),
		sig_midSplit:   ui.NewSignal[float32](220),
	}
	workbench.memo_activeBarDirection = ui.NewMemo(func() ActiveBarDirection { return workbench.sig_activeBarDirection.Get() })
	workbench.memo_activeBarHide = ui.NewMemo(func() bool { return workbench.sig_activeBarHide.Get() })

	workbench.memo_toolBarHide = ui.NewMemo(func() bool { return workbench.sig_toolBarHide.Get() })
	workbench.memo_statusBarHide = ui.NewMemo(func() bool { return workbench.sig_statusBarHide.Get() })

	workbench.memo_leftPanelHide = ui.NewMemo(func() bool { return workbench.sig_leftPanelHide.Get() })
	workbench.memo_rightPanelHide = ui.NewMemo(func() bool { return workbench.sig_rightPanelHide.Get() })
	workbench.memo_bottomPanelHide = ui.NewMemo(func() bool { return workbench.sig_bottomPanelHide.Get() })

	workbench.memo_leftSplit = ui.NewMemo(func() float32 { return workbench.sig_leftSplit.Get() })
	workbench.memo_rightSplit = ui.NewMemo(func() float32 { return workbench.sig_rightSplit.Get() })
	workbench.memo_midSplit = ui.NewMemo(func() float32 { return workbench.sig_midSplit.Get() })
	workbench.memo_midSplit = ui.NewMemo(func() float32 { return workbench.sig_midSplit.Get() })

	return workbench
}

func (w *WorkbenchWindow) View() {
	ui.Column().Style(CommonStyle).Children(func() {
		// tool bar
		ui.Box().Style(ToolBarStyle).Hidden(w.memo_toolBarHide)
		ui.Box().Style(s.Grow(1)).Children(func() {
			ui.Row().Children(func() {
				// left active bar
				w.activeBarView(ABD_Default)

				ui.Split(w.sig_leftSplit, func() {
					w.leftPanelView()
				}, func() {
					ui.Split(w.sig_rightSplit, func() {
						ui.SplitVertical(w.sig_midSplit, func() {
							w.centerPanelView()
						}, func() {
							w.bottomPanelView()
						}).Second().Collapsed(w.memo_bottomPanelHide).Style(CommonStyle)
					}, func() {
						w.rightPanelView()
					}).Second().Collapsed(w.memo_rightPanelHide).Style(CommonStyle)
				}).Collapsed(w.memo_leftPanelHide).Style(CommonStyle)
			}).Style(CommonStyle)
		})

		// status bar
		ui.Box().Style(StatusBarStyle).Hidden(w.memo_statusBarHide)
	})
}

func (w *WorkbenchWindow) activeBarView(abc ActiveBarDirection) ui.Element {
	return ui.Box().Hidden(w.activeBarHideFunc(abc)).Style(
		s.Background(s.RGB(86, 88, 88)),
		s.Width(VerticalActiveBarWidth),
		s.Height(s.Fill),
	).Children(func() {
		selected := ui.NewSignal("Folders")
		ui.Button("").Style(s.Padding(0), s.Width(s.Fill), s.Height(VerticalActiveBarWidth), s.Background(s.Transparent), s.BorderColor(s.Transparent)).
			Children(func() {
				ui.Icon(icons.Folders).Style(s.Width(23), s.Height(23))
			}).
			Tooltip("Folders").
			Label("Folders").
			Selected(func() bool {
				return selected.Get() == "Folders"
			}).
			OnClick(func() {
				selected.Set("Folders")
			})
		ui.Button("").Style(s.Padding(0), s.Width(s.Fill), s.Height(VerticalActiveBarWidth), s.Background(s.Transparent), s.BorderColor(s.Transparent)).
			Children(func() {
				ui.Icon(icons.Search).Style(s.Width(23), s.Height(23))
			}).
			Tooltip("Search").
			Label("Search").
			Selected(func() bool {
				return selected.Get() == "Search"
			}).
			Selected(func() bool {
				return selected.Get() == "Search"
			}).
			OnClick(func() {
				selected.Set("Search")
			})
		ui.Spacer()
		ui.Button("").Style(s.Padding(0), s.Width(s.Fill), s.Height(VerticalActiveBarWidth), s.Background(s.Transparent), s.BorderColor(s.Transparent)).
			Children(func() {
				ui.Icon(icons.Setting).Style(s.Width(23), s.Height(23))
			}).Tooltip("Setting").Style(s.Background(s.Transparent), s.BorderColor(s.Transparent))
	})
}
func (w *WorkbenchWindow) activeBarHideFunc(abd ActiveBarDirection) func() bool {
	return func() bool {
		return w.memo_activeBarDirection.Get() != abd || w.memo_activeBarHide.Get()
	}
}

func (w *WorkbenchWindow) leftPanelView() {
	ui.ScrollView().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
	).Children(func() {
		// ui.Tree(
		// 	func() []*Node { return roots.Get().Nodes },
		// 	func(n *Node) int { return n.ID },
		// 	func(n *Node) []*Node { return n.Children },
		// 	func(n *Node, _ ui.TreeRow) {
		// 		ui.Text(n.Name)
		// 	},
		// ).Expanded(expanded).Select(selected).RowHeight(28)
	})
}

func (w *WorkbenchWindow) rightPanelView() {
	ui.Box()
}

func (w *WorkbenchWindow) bottomPanelView() {
	// ui.Box()
	term, err := terminal.New(terminal.Options{})
	if err != nil {
		log.Fatal(err)
	}

	terminal.View(term).Style(s.Width(s.Fill), s.Height(s.Fill)).Focus()
}

func (w *WorkbenchWindow) centerPanelView() {
	ui.Text("mid panle")
	ui.Button("tool bar visible").OnClick(func() {
		w.sig_toolBarHide.Update(func(b bool) bool { return !b })
	})
	ui.Button("status bar visible").OnClick(func() {
		w.sig_statusBarHide.Update(func(b bool) bool { return !b })
	})
	ui.Spacer()
	ui.Button("active bar visible").OnClick(func() {
		w.sig_activeBarHide.Update(func(b bool) bool { return !b })
	})
	ui.Button("active bar left").OnClick(func() {
		w.sig_activeBarDirection.Set(ABD_Default)
	})
	ui.Button("active bar left top").OnClick(func() {
		w.sig_activeBarDirection.Set(ABD_Default_Top)
	})
	ui.Button("active bar let bottom").OnClick(func() {
		w.sig_activeBarDirection.Set(ABD_Default_Bottom)
	})
	ui.Button("active bar right").OnClick(func() {
		w.sig_activeBarDirection.Set(ABD_Right)
	})
	ui.Button("active bar right top").OnClick(func() {
		w.sig_activeBarDirection.Set(ABD_Right_Top)
	})
	ui.Button("active bar right bottom").OnClick(func() {
		w.sig_activeBarDirection.Set(ABD_Right_Bottom)
	})
	ui.Spacer()
	ui.Button("left panle visibble").OnClick(func() {
		w.sig_leftPanelHide.Update(func(b bool) bool { return !b })
	})
	ui.Button("right panle visibble").OnClick(func() {
		w.sig_rightPanelHide.Update(func(b bool) bool { return !b })
	})
	ui.Button("bottom panle visibble").OnClick(func() {
		w.sig_bottomPanelHide.Update(func(b bool) bool { return !b })
	})
	ui.Spacer()

}

func (w *WorkbenchWindow) createMenu() *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Label: "文件", Submenu: []*mygo.MenuItem{
			{ID: "New", Label: "new"},
			mygo.Separator(),
			{
				ID: "Open File", Label: "Open File...",
			}, {
				ID:          "Open Folder",
				Label:       "Open Folder...",
				Accelerator: "cmd+o",
				Click: func(item *mygo.MenuItem, win *mygo.Window) {
					// Pick files.
					paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
						Parent:    win,
						Title:     "Import",
						Directory: true,
						Multiple:  true,
					}) // nil when canceled

					println(paths[0], err)
				},
			},
			mygo.Separator(),
			{Role: mygo.RoleClose},
		}},
		{Role: mygo.RoleEditMenu},
		{Label: "View", Submenu: []*mygo.MenuItem{
			{ID: "sidebar", Label: "Show Sidebar", Type: mygo.MenuItemCheckbox, Checked: true, Click: func(item *mygo.MenuItem, win *mygo.Window) {}},
			mygo.Separator(),
			{Label: "List", Type: mygo.MenuItemRadio, Checked: true},
			{Label: "Grid", Type: mygo.MenuItemRadio},
			mygo.Separator(),
			{Role: mygo.RoleToggleDevTools},
			{Role: mygo.RoleToggleFullScreen},
		}},
		{Role: mygo.RoleWindowMenu},
	})
}

func NewWindow(a *app.App) *mygo.Window {
	workbench := newWorkBench(a)

	w := mygo.NewWindow(mygo.WindowOptions{
		Title:     "go-code",
		Width:     1300,
		Height:    800,
		MinWidth:  400,
		MinHeight: 270,
		// Opens where the user left it last time.
		StateKey: "main",
		// The window shows the interface MyGo draws, not a web page.
		Content: ui.View(workbench.View),
	})
	workbench.w = w
	w.OnFocus(func() {
		a.CurrentWindow = w
	})

	mygo.App.SetMenu(workbench.createMenu())

	return w
}
