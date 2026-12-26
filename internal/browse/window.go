package browse

import (
	"fmt"

	"github.com/DoYoungDo/go-code/internal/app"
	"github.com/DoYoungDo/go-code/internal/icons"
	"github.com/DoYoungDo/go-code/internal/theme"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Workbench struct {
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

	projects []*PathNode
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
	VerticalActiveBarWidth    = 45
	HorizontalActiveBarHeight = 30
)

var (
	WindowStyle  = s.Of(s.Width(s.Fill), s.Height(s.Fill) /* , s.Background(s.RGB(158, 233, 53)) */)
	ToolBarStyle = s.Of(s.Width(s.Fill), s.Height(ToolBarHeight), s.MinHeight(ToolBarHeight), s.MaxHeight(ToolBarHeight),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(s.RGB(86, 88, 88)))
	StatusBarStyle = s.Of(s.Width(s.Fill), s.Height(StatusBarHeight), s.MinHeight(StatusBarHeight), s.MaxHeight(StatusBarHeight), s.Position(s.Absolute), s.Bottom(0),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(s.RGB(86, 88, 88)))
)

type PathNode struct {
	Path string
	Name string
	Kids []*PathNode
}

func newWorkBench(a *app.App) *Workbench {
	workbench := &Workbench{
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
		projects: []*PathNode{
			{Path: "/src", Name: "src", Kids: []*PathNode{
				{Path: "/src/main.go", Name: "main.go"},
			}},
			{Path: "main.go", Name: "main.go"},
		},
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

func (w *Workbench) View() {
	space := theme.Space0

	ui.Column().Style(WindowStyle).Children(func() {
		// tool bar
		ui.Box().Style(ToolBarStyle).Hidden(w.memo_toolBarHide)
		ui.Row().Children(func() {
			// left active bar
			w.activeBarView(ABD_Default)

			ui.Box().Children(func() {
				ui.Split(w.sig_leftSplit, func() {
					w.leftPanelView()
				}, func() {
					ui.Split(w.sig_rightSplit, func() {
						ui.SplitVertical(w.sig_midSplit, func() {
							w.centerPanelView()
						}, func() {
							w.bottomPanelView()
						}).Second().Collapsed(w.memo_bottomPanelHide).Style(s.Width(s.Fill), s.Height(s.Fill))
					}, func() {
						w.rightPanelView()
					}).Second().Collapsed(w.memo_rightPanelHide).Style(s.Width(s.Fill), s.Height(s.Fill))
				}).Collapsed(w.memo_leftPanelHide).Style(s.Width(s.Fill), s.Height(s.Fill), s.Opacity(0.4))
			}).Style(s.Position(s.Absolute), s.Left(func() float32 {
				if w.memo_activeBarDirection.Get() == ABD_Default && !w.memo_activeBarHide.Get() {
					return VerticalActiveBarWidth + float32(space)
				}
				return 0
			}), s.Right(func() float32 {
				if w.memo_activeBarDirection.Get() == ABD_Right && !w.memo_activeBarHide.Get() {
					return VerticalActiveBarWidth + float32(space)
				}
				return 0
			}), s.Top(0), s.Bottom(0))

			// right active bar
			w.activeBarView(ABD_Right).Style(s.Position(s.Absolute), s.Right(0))
		}).Style(s.Position(s.Absolute), s.Top(func() float32 {
			if w.memo_toolBarHide.Get() {
				return 0
			}
			return ToolBarHeight + float32(space)
		}), s.Bottom(func() float32 {
			if w.memo_statusBarHide.Get() {
				return 0
			}
			return StatusBarHeight + float32(space)
		}), s.Left(0), s.Right(0), s.Margin(0), s.Padding(0))
		// status bar
		ui.Box().Style(StatusBarStyle).Hidden(w.memo_statusBarHide)
	})
}

func (w *Workbench) activeBarView(abc ActiveBarDirection) ui.Element {
	return ui.Box().Hidden(w.activeBarHideFunc(abc)).Style(
		s.Width(VerticalActiveBarWidth),
		s.Height(s.Fill),
		s.BorderWidth(0, 1, 0, 0),
		s.BorderColor(s.RGB(86, 88, 88)),
	).Children(func() {
		ui.Button("").Children(func() {
			ui.Icon(icons.Folders).Style(s.Width(20), s.Height(20))
		}).Tooltip("folders").Style(s.Background(s.Transparent), s.BorderColor(s.Transparent))
		ui.Spacer()
		ui.Button("").Children(func() {
			ui.Icon(icons.Setting).Style(s.Width(20), s.Height(20))
		}).Tooltip("Setting").Style(s.Background(s.Transparent), s.BorderColor(s.Transparent))
	})
}
func (w *Workbench) activeBarHideFunc(abd ActiveBarDirection) func() bool {
	return func() bool {
		return w.memo_activeBarDirection.Get() != abd || w.memo_activeBarHide.Get()
	}
}

type Node struct {
	ID       int
	Name     string
	Children []*Node
}

type TreeData struct {
	Nodes []*Node
}

var (
	roots    = ui.NewSignalFunc(TreeData{}, nil)
	selected = ui.NewSignal(0)
	expanded = ui.NewSet(1)
	nextID   = 2
)

func init() {
	const count = 5000

	children := make([]*Node, 0, count)
	for i := 1; i <= count; i++ {
		children = append(children, &Node{
			ID:   i + 1,
			Name: fmt.Sprintf("节点 %d", i),
		})
	}

	roots.Set(TreeData{
		Nodes: []*Node{{
			ID:       1,
			Name:     "根",
			Children: children,
		}},
	})
}

func find(nodes []*Node, id int) *Node {
	for _, n := range nodes {
		if n.ID == id {
			return n
		}
		if c := find(n.Children, id); c != nil {
			return c
		}
	}
	return nil
}

func add() {
	data := roots.Get()
	nodes := append([]*Node(nil), data.Nodes...)

	p := find(nodes, selected.Peek())
	if p == nil {
		p = nodes[0]
	}

	children := append([]*Node(nil), p.Children...)
	children = append(children, &Node{
		ID:   nextID,
		Name: fmt.Sprintf("节点 %d", nextID),
	})
	nextID++
	p.Children = children

	roots.Set(TreeData{Nodes: nodes})
	expanded.Add(p.ID)
}

func remove(nodes []*Node, id int) []*Node {
	out := make([]*Node, 0, len(nodes))

	for _, n := range nodes {
		if n.ID == id {
			continue
		}

		n.Children = remove(n.Children, id)
		out = append(out, n)
	}

	return out
}

func del() {
	id := selected.Peek()
	if id == 0 {
		return
	}

	data := roots.Get()
	roots.Set(TreeData{Nodes: remove(data.Nodes, id)})
	selected.Set(0)
}

func (w *Workbench) leftPanelView() {
	ui.ScrollView().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
	).Children(func() {
		ui.Tree(
			func() []*Node { return roots.Get().Nodes },
			func(n *Node) int { return n.ID },
			func(n *Node) []*Node { return n.Children },
			func(n *Node, _ ui.TreeRow) {
				ui.Text(n.Name)
			},
		).Expanded(expanded).Select(selected).RowHeight(28)
	})
}

func (w *Workbench) rightPanelView() {
	ui.Box()
}

func (w *Workbench) bottomPanelView() {
	ui.Box()
}

func (w *Workbench) centerPanelView() {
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

func (w *Workbench) createMenu() *mygo.Menu {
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
