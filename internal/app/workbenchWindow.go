package app

import (
	"log"
	"os"
	"path/filepath"

	"github.com/DoYoungDo/go-code/internal/icons"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/terminal"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

type WorkbenchWindow struct {
	w *mygo.Window

	app *App

	sig_activeBarDirection  *ui.Signal[ActiveBarDirection]
	memo_activeBarDirection *ui.Memo[ActiveBarDirection]

	sig_activeBarHide  *ui.Signal[bool]
	memo_activeBarHide *ui.Memo[bool]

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

	sig_leftSplit   *ui.Signal[float32]
	memo_leftSplit  *ui.Memo[float32]
	sig_rightSplit  *ui.Signal[float32]
	memo_rightSplit *ui.Memo[float32]
	sig_midSplit    *ui.Signal[float32]
	memo_midSplit   *ui.Memo[float32]

	leftPanelRouter *ui.Router

	sig_activeBarItems *ui.Signal[[]activeBarItem]

	sig_activeBarSelect  *ui.Signal[panelPagePath]
	memo_activeBarSelect *ui.Memo[panelPagePath]

	sig_rootProjectNode *ui.Signal[[]*projectNode]
	set_rootProjectNode *ui.Set[string]

	sig_openTabs *ui.Signal[[]*openTab]
	sig_openTab  *ui.Signal[int]

	sig_miniMapDirection  *ui.Signal[ActiveBarDirection]
	memo_miniMapDirection *ui.Memo[ActiveBarDirection]
	sig_miniMapHide       *ui.Signal[bool]
}

type ActiveBarDirection = string

const (
	ABD_Default        ActiveBarDirection = "default"
	ABD_Default_Top    ActiveBarDirection = "top"
	ABD_Default_Bottom ActiveBarDirection = "bottom"
)

type MiniMapDirection = string

const (
	MMD_default MiniMapDirection = "right"
	MMD_Left    MiniMapDirection = "left"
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
		// s.Background(s.RGB(186, 208, 161)),
	)

	StatusBarStyle = s.Of(s.Width(s.Fill), s.Height(StatusBarHeight),
		s.MinHeight(StatusBarHeight), s.MaxHeight(StatusBarHeight),
		s.Background(s.RGB(186, 208, 161)),
	)
)

type panelPagePath = string
type activeBarItem struct {
	path     panelPagePath
	icon     *ui.SVG
	toolTip  string
	title    string
	dirction ActiveBarDirection
}

type projectNode struct {
	path  string
	name  string
	isDir bool
	kids  []*projectNode
}

type openTab struct {
	projectNode
	isPreview bool
	isLazy    bool
}

func newWorkBench(a *App) *WorkbenchWindow {

	sig_activeBarDirection := ui.NewSignal(ABD_Default)
	sig_activeBarHide := ui.NewSignal(false)

	sig_toolBarHide := ui.NewSignal(false)
	sig_statusBarHide := ui.NewSignal(false)

	sig_leftPanelHide := ui.NewSignal(false)
	sig_rightPanelHide := ui.NewSignal(false)
	sig_bottomPanelHide := ui.NewSignal(true)

	sig_leftSplit := ui.NewSignal[float32](220)
	sig_rightSplit := ui.NewSignal[float32](220)
	sig_midSplit := ui.NewSignal[float32](220)
	activeBarItems := []activeBarItem{
		{
			path:     "panelPath-folders",
			icon:     icons.Folders,
			toolTip:  "Folders",
			title:    "Folders",
			dirction: ABD_Default,
		}, {
			path:     "panelPath-search",
			icon:     icons.Search,
			toolTip:  "Search",
			title:    "Search",
			dirction: ABD_Default,
		}}
	leftPanelRouter := ui.NewRouter(activeBarItems[0].path)

	sig_activeBarItems := ui.NewSignalFunc(activeBarItems, nil)
	sig_activeBarSelect := ui.NewSignal(activeBarItems[0].path)

	sig_rootProjectNode := ui.NewSignalFunc([]*projectNode{}, nil)

	sig_openTabs := ui.NewSignalFunc([]*openTab{}, nil)
	set_openTab := ui.NewSignal(-1)

	sig_miniMapDirection := ui.NewSignal(MMD_default)
	sig_miniMapHide := ui.NewSignal(true)

	workbench := &WorkbenchWindow{
		app:                     a,
		sig_activeBarDirection:  sig_activeBarDirection,
		memo_activeBarDirection: ui.NewMemo(func() ActiveBarDirection { return sig_activeBarDirection.Get() }),

		sig_activeBarHide:  sig_activeBarHide,
		memo_activeBarHide: ui.NewMemo(func() bool { return sig_activeBarHide.Get() }),

		sig_toolBarHide:  sig_toolBarHide,
		memo_toolBarHide: ui.NewMemo(func() bool { return sig_toolBarHide.Get() }),

		sig_statusBarHide:  sig_statusBarHide,
		memo_statusBarHide: ui.NewMemo(func() bool { return sig_statusBarHide.Get() }),

		sig_leftPanelHide:  sig_leftPanelHide,
		memo_leftPanelHide: ui.NewMemo(func() bool { return sig_leftPanelHide.Get() }),

		sig_rightPanelHide:  sig_rightPanelHide,
		memo_rightPanelHide: ui.NewMemo(func() bool { return sig_rightPanelHide.Get() }),

		sig_bottomPanelHide:  sig_bottomPanelHide,
		memo_bottomPanelHide: ui.NewMemo(func() bool { return sig_bottomPanelHide.Get() }),

		sig_leftSplit:  sig_leftSplit,
		memo_leftSplit: ui.NewMemo(func() float32 { return sig_leftSplit.Get() }),

		sig_rightSplit:  sig_rightSplit,
		memo_rightSplit: ui.NewMemo(func() float32 { return sig_rightSplit.Get() }),

		sig_midSplit:  sig_midSplit,
		memo_midSplit: ui.NewMemo(func() float32 { return sig_midSplit.Get() }),

		leftPanelRouter: leftPanelRouter,

		sig_activeBarItems: sig_activeBarItems,

		sig_activeBarSelect:  sig_activeBarSelect,
		memo_activeBarSelect: ui.NewMemo(func() panelPagePath { return sig_activeBarSelect.Get() }),

		sig_rootProjectNode: sig_rootProjectNode,

		set_rootProjectNode: ui.NewSet(""),

		sig_openTabs: sig_openTabs,
		sig_openTab:  set_openTab,

		sig_miniMapDirection:  sig_miniMapDirection,
		memo_miniMapDirection: ui.NewMemo(func() ActiveBarDirection { return sig_miniMapDirection.Get() }),

		sig_miniMapHide: sig_miniMapHide,
	}

	return workbench
}

func (w *WorkbenchWindow) View() {
	ui.Column().Style(CommonStyle).Children(func() {
		// tool bar
		w.toolBarView()
		ui.Box().Style(s.Grow(1)).Children(func() {
			ui.Row().Children(func() {
				// left active bar
				w.activeBarView()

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

func (w *WorkbenchWindow) toolBarView() {
	bold := ui.NewSignal(false)
	italic := ui.NewSignal(false)
	toggled := s.Checked(s.Background(s.Palette.Accent.Alpha(0.18)))

	ui.Toolbar(func() {
		ui.BackButton(w.leftPanelRouter)
		ui.ForwardButton(w.leftPanelRouter)
		ui.Button("Bold").Style(toggled).Checked(bold).OnClick(func() { bold.Set(!bold.Peek()) })
		ui.Button("Italic").Style(toggled).Checked(italic).OnClick(func() { italic.Set(!italic.Peek()) })
		ui.Spacer()

		ui.Button("Share")
	}).Label("Format").
		Style(ToolBarStyle).Hidden(w.memo_toolBarHide)
}

func (w *WorkbenchWindow) activeBarView() {
	ui.Show(func() bool {
		return w.memo_activeBarDirection.Get() == ABD_Default && !w.memo_activeBarHide.Get()
	}, func() {
		ui.Box().Style(
			s.Background(s.RGB(86, 88, 88)),
			s.Width(VerticalActiveBarWidth),
			s.Height(s.Fill),
		).Children(func() {
			ui.List(w.sig_activeBarItems, func(i activeBarItem) panelPagePath { return i.path }, func(i activeBarItem, r ui.ListRow) {
				ui.Button("").
					Style(s.Padding(0), s.Width(s.Fill), s.Height(VerticalActiveBarWidth), s.Background(s.Transparent), s.BorderColor(s.Transparent)).
					Children(func() {
						ui.Icon(i.icon).Style(s.Width(VerticalActiveBarWidth/2), s.Height(VerticalActiveBarWidth/2))
					}).
					Tooltip(i.toolTip).
					Selected(func() bool {
						return w.sig_activeBarSelect.Get() == i.path
					}).
					OnClick(func() {
						w.sig_activeBarSelect.Set(i.path)
						w.leftPanelRouter.Replace(i.path)
					})
			}).
				Reorder(func(rows []int, to int) {
					w.sig_activeBarItems.Set(ui.MoveItems(w.sig_activeBarItems.Peek(), rows, to))
				})

			ui.Spacer()
			ui.Button("").Style(s.Padding(0), s.Width(s.Fill), s.Height(VerticalActiveBarWidth), s.Background(s.Transparent), s.BorderColor(s.Transparent)).
				Children(func() {
					ui.Icon(icons.Setting).Style(s.Width(23), s.Height(23))
				}).Tooltip("Setting").Style(s.Background(s.Transparent), s.BorderColor(s.Transparent))
		})
	})
}

func (w *WorkbenchWindow) leftPanelView() {
	createBarContent := func() {
		// itemsSig := ui.NewSignalFunc(w.activeBarItems, nil)
		ui.For(w.sig_activeBarItems, func(i activeBarItem) panelPagePath { return i.path }, func(i activeBarItem) {
			ui.Button("").
				Style(s.Padding(0), s.Width(HorizontalActiveBarHeight), s.Height(s.Fill), s.Background(s.Transparent), s.BorderColor(s.Transparent)).
				Children(func() {
					ui.Icon(i.icon).Style(s.Width(HorizontalActiveBarHeight/2), s.Height(HorizontalActiveBarHeight/2))
				}).
				Tooltip(i.toolTip).
				Selected(func() bool {
					return w.sig_activeBarSelect.Get() == i.path
				}).
				OnClick(func() {
					w.sig_activeBarSelect.Set(i.path)
					w.leftPanelRouter.Replace(i.path)
				})
		})
	}
	createBar := func(abd ActiveBarDirection) {
		ui.Show(func() bool {
			return w.memo_activeBarDirection.Get() == abd && !w.memo_activeBarHide.Get()
		}, func() {
			ui.Row().Style(
				s.Background(s.RGB(86, 88, 88)),
				s.Width(s.Fill),
				s.Height(HorizontalActiveBarHeight),
			).Children(createBarContent)
		})
	}

	createBar(ABD_Default_Top)
	ui.ScrollView().Style(CommonStyle).Children(func() {
		w.leftPanelRouter.Transition = ui.PageNone
		w.leftPanelRouter.View(func(r *ui.Route) {
			switch {
			case r.Match("panelPath-folders"):
				ui.Row().Children(func() {
					ui.Text("Folder")
					ui.Spacer()
					ui.Button("x")
					ui.Button("x")
					ui.Button("x")
					ui.Button("x")
					ui.Button("x")
				}).Style(s.Width(s.Fill), s.Height(30))

				expand := ui.NewSet("")
				ui.Tree(w.sig_rootProjectNode,
					func(n *projectNode) string { return n.path },
					func(n *projectNode) []*projectNode { return n.kids },
					func(n *projectNode, r ui.TreeRow) {
						r.ListRow.Element().OnClick(func() {
							if n.isDir {
								if r.Expanded() {
									expand.Delete(n.path)
								} else {
									expand.Add(n.path)
								}
							} else {
								w.sig_openTabs.Update(func(ot []*openTab) []*openTab {
									for _, o := range ot {
										if o.path == n.path {
											return ot
										}
									}
									return append(ot, &openTab{
										projectNode: *n,
										isPreview:   true,
									})
								})

								w.sig_openTab.Set(func() int {
									tbs := w.sig_openTabs.Peek()
									for i, tb := range tbs {
										if tb.path == n.path {
											return i
										}
									}
									return -1
								}())
							}
						}).OnPointer(func(pe ui.PointerEvent) {
							if pe.Kind == ui.PointerPress && pe.Clicks == 2 {
								println("d cllick")
							} else if pe.Kind == ui.PointerPress && pe.Button == 1 {
								println("r cllick")
							}
						})
						ui.Icon(icons.Folders)
						ui.Text(n.name)
						ui.Spacer()
						ui.Text("m")
					}).
					Expanded(expand).
					SelectMany(w.set_rootProjectNode)
			case r.Match("panelPath-search"):
				ui.Row().Children(func() {
					ui.Text("Search")
					ui.Spacer()
					ui.Button("x")
					ui.Button("x")
					ui.Button("x")
					ui.Button("x")
					ui.Button("x")
				}).Style(s.Width(s.Fill), s.Height(30))
				ui.Row().Children(func() {
					ui.Button("^")
					ui.Column().Children(func() {
						ui.TextInput(ui.NewSignal("")).
							Placeholder("Search").
							OnSubmit(func() {}).
							Style(s.Width(s.Fill))
						ui.Row().Children(func() {
							ui.TextInput(ui.NewSignal("")).
								Placeholder("Replace").
								OnSubmit(func() {}).
								Style(s.Width(s.Fill))

							ui.Button("r")
						}).
							Style(s.Width(s.Fill))
					}).
						Style(s.Width(s.Fill))
				})
			default:
			}
		})
	})
	createBar(ABD_Default_Bottom)
}

func (w *WorkbenchWindow) rightPanelView() {
	// ui.TabPanels(tab, func() {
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
		w.sig_activeBarHide.Set(false)
	})
	ui.Button("active bar left top").OnClick(func() {
		w.sig_activeBarDirection.Set(ABD_Default_Top)
		w.sig_activeBarHide.Set(false)
	})
	ui.Button("active bar let bottom").OnClick(func() {
		w.sig_activeBarDirection.Set(ABD_Default_Bottom)
		w.sig_activeBarHide.Set(false)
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
	ui.Button("mini map default").OnClick(func() {
		w.sig_miniMapDirection.Set(MMD_default)
	})
	ui.Button("mini map left").OnClick(func() {
		w.sig_miniMapDirection.Set(MMD_Left)
	})
	ui.Button("mini map visible").OnClick(func() {
		w.sig_miniMapHide.Update(func(b bool) bool { return !b })
	})
	ui.Spacer()

	// })
}

func (w *WorkbenchWindow) bottomPanelView() {
	tab := ui.NewSignal(0)

	// tabs := ui.Tabs(tab, "General", "Output")
	tabs := ui.TabsBase(tab)
	tabs.OnClose(func(i int) {
		// println("close")
	})
	tabs.List.Style(s.Direction(s.Horizontal), s.Gap(4)).
		Children(func() {
			// ui.For(app.files, File.Path, func(f File) {
			tabs.Tab().Label("Terminal").
				Style().
				Children(func() {
					ui.Text("Terminal    ")
					tabs.CloseButton().
						Style(s.Padding(10)).
						Children(func() { ui.Text("×") })
				})
			// })
		})

	ui.TabPanels(tab, func() {
		// ui.Box()
		term, err := terminal.New(terminal.Options{})
		if err != nil {
			log.Fatal(err)
		}

		terminal.View(term).Style(s.Width(s.Fill), s.Height(s.Fill)).Focus()
	})
}

func (w *WorkbenchWindow) centerPanelView() {
	tabs := ui.TabsBase(w.sig_openTab)
	tabs.OnClose(func(i int) {})
	tabs.List.Style(s.Direction(s.Horizontal), s.Gap(4)).
		Children(func() {
			ui.For(w.sig_openTabs, func(t *openTab) string { return t.path }, func(t *openTab) {
				tabs.Tab().
					Style().
					Children(func() {
						ui.Text(t.name)
						tabs.CloseButton().
							Style(s.Padding(10)).
							Children(func() { ui.Text("×") })
					})
			})
		})
	ui.Dynamic(func() {
		tabs := w.sig_openTabs.Get()
		tabCreators := func() []func() {
			fns := make([]func(), 0)
			for _, tab := range tabs {
				fns = append(fns, func() {
					code, _ := os.ReadFile(tab.path)
					buf := editor.NewBuffer(string(code))
					buf.SetLanguage(editor.LanguageFor(tab.path))
					st := &editor.State{Buffer: buf, WrapGuides: []int{100}}

					ui.Show(func() bool {
						return w.sig_miniMapDirection.Get() == MMD_default
					}, func() {
						ui.ZStack().
							Style(s.Width(s.Fill), s.Height(s.Fill)).
							Children(func() {
								editor.View(st).
									Style(s.Width(s.Fill), s.Height(s.Fill))

								editor.Minimap(st).
									Hidden(w.sig_miniMapHide).
									Style(s.Height(s.Fill), s.Position(s.Absolute), s.Right(2))
							})
					}, func() {
						ui.Row().Children(func() {
							editor.Minimap(st).
								Hidden(w.sig_miniMapHide).
								Style(s.Height(s.Fill))
							editor.View(st).
								Style(CommonStyle)
						}).
							Style(CommonStyle)
					})

				})
			}
			return fns
		}
		ui.TabPanels(w.sig_openTab, tabCreators()...)
	})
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
						Multiple:  false,
					}) // nil when canceled

					if err != nil {
						log.Fatal(err)
					}

					if len(paths) == 0 {
						return
					}

					var fillPathDir func(dir string) []*projectNode
					fillPathDir = func(dir string) []*projectNode {
						kids := make([]*projectNode, 0)
						items, err := os.ReadDir(dir)
						if err != nil {
							return nil
						}
						for _, item := range items {
							subDir := filepath.Join(dir, item.Name())
							var subKids []*projectNode = nil
							if item.IsDir() {
								subKids = append([]*projectNode{}, fillPathDir(subDir)...)
							}
							node := &projectNode{
								path:  subDir,
								name:  item.Name(),
								isDir: item.IsDir(),
								kids:  subKids,
							}
							kids = append(kids, node)
						}

						return kids
					}

					projectPath := paths[0]
					node := &projectNode{
						path:  projectPath,
						name:  filepath.Base(projectPath),
						kids:  fillPathDir(projectPath),
						isDir: true,
					}

					w.sig_rootProjectNode.Set([]*projectNode{node})

					// println(paths[0], err)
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

func NewWindow(a *App) *mygo.Window {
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
