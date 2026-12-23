package main

import (
	"log"

	"github.com/DoYoungDo/go-code/internal/app"
	"github.com/DoYoungDo/go-code/internal/browse"
	"github.com/egoist/mygo"
)

func main() {
	a := app.New()
	mygo.App.WhenReady(func() {
		browse.NewWindow(a)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
