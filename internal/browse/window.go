package browse

import (
	"log"
	"os"

	"github.com/DoYoungDo/go-code/internal/app"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/terminal"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// var (
// 	page  = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(0), s.Padding(0), s.Background(s.RGB(222, 119, 41)))
// 	title = s.Of(s.FontSize(26), s.FontWeight(s.Bold))
// 	muted = s.TextColor(s.Palette.TextMuted)
// )

// // view makes the window's interface. It runs once, as the window opens.
// func (a *app) view() {
// 	mailbox := ui.NewSignal("inbox")
// 	unread := ui.NewSignal(3)

// 	text, _ := os.ReadFile("/Users/doyoung/Project/testHBuilderXTsgo/Uniappx-Dom2-BigStyleTest-uniapp-x-dom2-tsgo/style/large_test.css")
// 	buf := editor.NewBuffer(string(text))
// 	buf.SetLanguage(editor.LanguageNamed("css"))
// 	st := &editor.State{Buffer: buf}

// 	sidebarWidth := ui.NewSignal[float32](220)

// 	ui.Column().Style(page).Children(func() {
// 		ui.Row().Style(page).Children(func() {
// 			ui.Sidebar(mailbox, func() {}).
// 				Style(page, s.Width(50), s.Height(s.Fill)).
// 				Children(func() {
// 					ui.SidebarItem("inbox", nil, "Inbox").
// 						Children(func() {
// 							ui.Show(func() bool { return unread.Get() > 0 }, func() {
// 								ui.Badge(func() string { return fmt.Sprint(unread.Get()) })
// 							})
// 						})
// 					ui.SidebarItem("sent", nil, "Sent").OnClick(func() {
// 						w := mygo.NewWindow(mygo.WindowOptions{
// 							Title:     "go-code1",
// 							Width:     1300,
// 							Height:    800,
// 							MinWidth:  400,
// 							MinHeight: 270,
// 							// Opens where the user left it last time.
// 							StateKey: "main",
// 							// The window shows the interface MyGo draws, not a web page.
// 							Content: ui.View(a.view),
// 						})
// 						w.OnFocus(func() {
// 							a.currentWindow = w
// 						})
// 					})
// 				})
// 			ui.Split(sidebarWidth, func() {
// 				ui.Box().Style(page, s.Width(200))
// 			}, func() {
// 				ui.ZStack().Style(page, s.Height(s.Fill)).Children(func() {
// 					editor.View(st).Style(s.Radius(50), s.Background(s.RGB(249, 228, 198)), s.Opacity(0.9), s.Width(s.Fill), s.Height(s.Fill)).OnChange(func() {
// 					})
// 					editor.Minimap(st).Style(s.Position(s.Absolute), s.Top(0), s.Height(s.Fill), s.Right(10))
// 				})
// 			}).Second().Style(s.Width(s.Fill), s.Height(s.Fill)).OnChange(func() {
// 				println("width", sidebarWidth.Get())
// 				a.currentWindow.SetTitle(fmt.Sprintf("width%v", sidebarWidth.Get()))
// 			})

//			})
//			ui.Box().Style(s.Height(20), s.Background(s.RGB(110, 152, 233)))
//		})
//	}
type Workbench struct {
	w *mygo.Window
}

type ActivetyBarPosition = string

const (
	Default ActivetyBarPosition = "default"
	Top     ActivetyBarPosition = "top"
	Bottom  ActivetyBarPosition = "bottom"
)

func (w *Workbench) View() {
	s1 := ui.NewSignal[float32](220)
	s2 := ui.NewSignal[float32](220)
	s3 := ui.NewSignal[float32](220)

	text, _ := os.ReadFile("internal/browse/window.go")
	buf := editor.NewBuffer(string(text))
	buf.SetLanguage(editor.LanguageNamed("go"))
	// st := &editor.State{Buffer: buf}

	s5 := ui.NewSignal("")
	// s6 := ui.NewSignal("")

	term, err := terminal.New(terminal.Options{})
	if err != nil {
		log.Fatal(err)
	}

	type Node struct {
		Path string
		Kids []*Node
	}

	// chosen := ui.NewSignal("main.go")
	// open := ui.NewSet("./")
	root := make([]*Node, 0)
	root = append(root, &Node{Path: "./"})
	root[0].Kids = make([]*Node, 0)
	root[0].Kids = append(root[0].Kids, &Node{Path: "./main.go"})

	toolBarHide := ui.NewSignal(false)
	statusBarHide := ui.NewSignal(false)
	bottomPaneHide := ui.NewSignal(true)
	leftPaneHide := ui.NewSignal(false)
	rightPaneHide := ui.NewSignal(true)
	activetyBarPostion := ui.NewSignal(Default)

	tab := ui.NewSignal(0)

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		// Top
		ui.Box().Style(s.Width(s.Fill), s.Height(30), s.Background(s.RGB(220, 121, 47))).Hidden(toolBarHide)
		// Mid
		ui.Box().Style(s.Width(s.Fill), s.Position(s.Absolute), s.Top(func() float32 {
			if toolBarHide.Get() {
				return 0
			}
			return 30
		}), s.Bottom(func() float32 {
			if statusBarHide.Get() {
				return 0
			}
			return 20
		})).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Sidebar(s5, func() {
					ui.SidebarItem("11", nil, "1").Style(s.Width(s.Fill), s.Height(50)).
						OnClick(func() {
							toolBarHide.Update(func(b bool) bool { return !b })
						})
					ui.SidebarItem("22", nil, "2").Style(s.Width(s.Fill), s.Height(50)).
						OnClick(func() {
							statusBarHide.Update(func(b bool) bool { return !b })
						})
					ui.SidebarItem("33", nil, "3").Style(s.Width(s.Fill), s.Height(50)).
						OnClick(func() {
							bottomPaneHide.Update(func(b bool) bool { return !b })
						})
					ui.SidebarItem("44", nil, "4").Style(s.Width(s.Fill), s.Height(50)).
						OnClick(func() {
							leftPaneHide.Update(func(b bool) bool { return !b })
						})
					ui.SidebarItem("55", nil, "5").Style(s.Width(s.Fill), s.Height(50)).
						OnClick(func() {
							rightPaneHide.Update(func(b bool) bool { return !b })
						})
					ui.SidebarItem("66", nil, "6").Style(s.Width(s.Fill), s.Height(50)).
						OnClick(func() {
							activetyBarPostion.Update(func(abp ActivetyBarPosition) ActivetyBarPosition {
								if abp == Default {
									return Top
								}
								return abp
							})
						})
				}).Style(s.Width(50), s.Height(s.Fill), s.Margin(0), s.Padding(0)).Hidden(func() bool {
					if activetyBarPostion.Get() == Default {
						return false
					}
					return true
				})

				ui.Split(s1, func() {
					// Left
					ui.Box().Style(s.Width(20), s.Height(s.Fill)).Children(func() {
						ui.Box().Children(func() {
							tabs := ui.TabsBase(tab)
							tabs.List.Style(s.Direction(s.Horizontal), s.Gap(5)).Children(func() {
								for _, name := range []string{"1", "2", "3", "4", "5", "6"} {
									tabs.Tab().Label(name).Style(s.Width(30)).Children(func() { ui.Text(name) }).OnClick(func() {
										if name == "6" {
											activetyBarPostion.Update(func(abp ActivetyBarPosition) ActivetyBarPosition {
												if abp == Top {
													return Bottom
												}
												return abp
											})
										}
									})
								}
							})
						}).Style(s.Width(s.Fill), s.Height(30), s.MinHeight(30), s.MaxHeight(30)).Hidden(func() bool {
							if activetyBarPostion.Get() == Top {
								return false
							}
							return true
						})

						ui.Box().Children(func() {
							// ui.Tree(root,
							// 	func(n *Node) string { return n.Path },
							// 	func(n *Node) []*Node { return n.Kids },
							// 	func(n *Node, r ui.TreeRow) {
							// 		ui.Text(path.Base(n.Path)).Style(s.NoWrap(true))
							// 	},
							// ).Style(s.Width(s.Fill), s.Height(s.Fill)).Select(chosen).Expanded(open).
							// 	RowLabel(func(n *Node) string { return path.Base(n.Path) }).
							// 	Label("Files")
							ui.Button("tree")
							ui.Spacer()
						}).Style(s.Width(s.Fill), s.Height(s.Fill))

						ui.Box().Children(func() {
							tabs := ui.TabsBase(tab)
							tabs.List.Style(s.Direction(s.Horizontal), s.Gap(5)).Children(func() {
								for _, name := range []string{"1", "2", "3", "4", "5", "6"} {
									tabs.Tab().Label(name).Style(s.Width(30)).Children(func() { ui.Text(name) }).OnClick(func() {
										if name == "6" {
											activetyBarPostion.Update(func(abp ActivetyBarPosition) ActivetyBarPosition {
												if abp == Bottom {
													return Default
												}
												return abp
											})
										}
									})
								}
							})
						}).Style(s.Width(s.Fill), s.Height(30), s.MinHeight(30), s.MaxHeight(30), s.Position(s.Absolute), s.Bottom(0)).Hidden(func() bool {
							if activetyBarPostion.Get() == Bottom {
								return false
							}
							return true
						})
					})
				}, func() {
					ui.Split(s2, func() {
						ui.SplitVertical(s3, func() {
							// // Mid-Top
							ui.Box().Style(s.Height(s.Fill)).Children(func() {
								// 	ui.ZStack().Style(s.Height(s.Fill)).Children(func() {
								// 		editor.View(st).Style(s.Background(s.RGB(249, 228, 198)), s.Opacity(0.9), s.Width(s.Fill), s.Height(s.Fill)).OnChange(func() {
								// 		})
								// 		editor.Minimap(st).Style(s.Position(s.Absolute), s.Top(0), s.Height(s.Fill), s.Right(10))
								// 	})
							})
						}, func() {
							// Mid-Bottom
							ui.Box().Style(s.Height(s.Fill), s.Width(200)).Children(func() {
								terminal.View(term).Style(s.Width(s.Fill), s.Height(s.Fill)).Focus()
							})
						}).Second().Collapsed(bottomPaneHide).Style(s.Width(s.Fill), s.Height(s.Fill))
					}, func() {
						// Right
						ui.Box().Style(s.Height(s.Fill), s.Width(300))
					}).Second().Collapsed(rightPaneHide).Style(s.Width(s.Fill), s.Height(s.Fill))
				}).Collapsed(leftPaneHide).Style(s.Width(s.Fill), s.Height(s.Fill))
			})
		})
		// Bottom
		ui.Box().Style(s.Width(s.Fill), s.Height(20), s.MinHeight(20), s.MaxHeight(20), s.Position(s.Absolute), s.Bottom(0), s.Background(s.RGB(110, 152, 233))).Hidden(statusBarHide)
	})
}

func NewWindow(a *app.App) *mygo.Window {
	window := &Workbench{}
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:     "go-code",
		Width:     1300,
		Height:    800,
		MinWidth:  400,
		MinHeight: 270,
		// Opens where the user left it last time.
		StateKey: "main",
		// The window shows the interface MyGo draws, not a web page.
		Content: ui.View(window.View),
	})
	window.w = w
	w.OnFocus(func() {
		a.CurrentWindow = w
	})
	return w
}
