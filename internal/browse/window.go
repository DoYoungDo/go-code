package browse

import (
	"github.com/DoYoungDo/go-code/internal/app"
	"github.com/DoYoungDo/go-code/internal/theme"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Workbench struct {
	w *mygo.Window

	sig_activeBarDirection *ui.Signal[ActiveBarDirection]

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
	VerticalActiveBarWidth    = 45
	HorizontalActiveBarHeight = 30
)

func (w *Workbench) View() {
	space := theme.Space2

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		// tool bar
		ui.Box().Style(s.Width(s.Fill), s.Height(30), s.Background(s.RGB(220, 121, 47))).Hidden(w.memo_toolBarHide)
		ui.Row().Children(func() {
			// left active bar
			ui.Box().Style(s.Width(45), s.Height(s.Fill), s.Background(s.RGB(166, 185, 115)), s.Opacity(0.3)).Hidden(w.activeBarHideFunc(ABD_Default))
			ui.Box().Children(func() {
				ui.Split(w.sig_leftSplit, func() {
					ui.Text("left panle")
				}, func() {
					ui.Split(w.sig_rightSplit, func() {
						ui.SplitVertical(w.sig_midSplit, func() {
							ui.Text("mid panle")
							ui.Button("tool bar visible").OnClick(func() {
								w.sig_toolBarHide.Update(func(b bool) bool { return !b })
							})
							ui.Button("status bar visible").OnClick(func() {
								w.sig_statusBarHide.Update(func(b bool) bool { return !b })
							})
							ui.Spacer()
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
						}, func() {
							ui.Text("bottom panle")
						}).Second().Collapsed(w.memo_bottomPanelHide).Style(s.Width(s.Fill), s.Height(s.Fill))
					}, func() {
						ui.Text("right panle")
					}).Second().Collapsed(w.memo_rightPanelHide).Style(s.Width(s.Fill), s.Height(s.Fill))
				}).Collapsed(w.memo_leftPanelHide).Style(s.Width(s.Fill), s.Height(s.Fill), s.Opacity(0.4))
			}).Style(s.Position(s.Absolute), s.Left(func() float32 {
				if w.memo_activeBarDirection.Get() == ABD_Default {
					return VerticalActiveBarWidth + float32(space)
				}
				return 0
			}), s.Right(func() float32 {
				if w.memo_activeBarDirection.Get() == ABD_Right {
					return VerticalActiveBarWidth + float32(space)
				}
				return 0
			}), s.Top(0), s.Bottom(0), s.Background(s.RGB(50, 214, 82)))
			// right active bar
			ui.Box().Style(s.Width(45), s.Height(s.Fill), s.Background(s.RGB(49, 227, 225)), s.Position(s.Absolute), s.Right(0), s.Opacity(0.3)).Hidden(w.activeBarHideFunc(ABD_Right))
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
		}), s.Left(0), s.Right(0))
		// status bar
		ui.Box().Style(s.Width(s.Fill), s.Height(20), s.MinHeight(20), s.MaxHeight(20), s.Position(s.Absolute), s.Bottom(0), s.Background(s.RGB(110, 152, 233))).Hidden(w.memo_statusBarHide)
	})
}

func (w *Workbench) activeBarHideFunc(abd ActiveBarDirection) func() bool {
	return func() bool {
		return w.memo_activeBarDirection.Get() != abd
	}
}

func NewWindow(a *app.App) *mygo.Window {
	workbench := &Workbench{
		sig_activeBarDirection: ui.NewSignal(ABD_Default),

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

	workbench.memo_toolBarHide = ui.NewMemo(func() bool { return workbench.sig_toolBarHide.Get() })
	workbench.memo_statusBarHide = ui.NewMemo(func() bool { return workbench.sig_statusBarHide.Get() })

	workbench.memo_leftPanelHide = ui.NewMemo(func() bool { return workbench.sig_leftPanelHide.Get() })
	workbench.memo_rightPanelHide = ui.NewMemo(func() bool { return workbench.sig_rightPanelHide.Get() })
	workbench.memo_bottomPanelHide = ui.NewMemo(func() bool { return workbench.sig_bottomPanelHide.Get() })

	workbench.memo_leftSplit = ui.NewMemo(func() float32 { return workbench.sig_leftSplit.Get() })
	workbench.memo_rightSplit = ui.NewMemo(func() float32 { return workbench.sig_rightSplit.Get() })
	workbench.memo_midSplit = ui.NewMemo(func() float32 { return workbench.sig_midSplit.Get() })
	workbench.memo_midSplit = ui.NewMemo(func() float32 { return workbench.sig_midSplit.Get() })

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
	return w
}
