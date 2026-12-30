package main

import (
	"log"

	"github.com/DoYoungDo/go-code/internal/app"
	"github.com/egoist/mygo"
)

func main() {
	a := app.New()
	mygo.App.WhenReady(func() {
		app.NewWindow(a)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
