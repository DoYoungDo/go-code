package app

import "github.com/egoist/mygo"

type App struct {
	CurrentWindow *mygo.Window
}

func New() *App {
	return &App{}
}
