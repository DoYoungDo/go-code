package app

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/panjf2000/ants/v2"
)

type App struct {
	CurrentWindow  *mygo.Window
	ConcurrentPool *ants.Pool
}

func New() *App {
	pool, err := ants.NewPool(100)
	if err != nil {
		log.Fatal(err)
	}
	return &App{
		ConcurrentPool: pool,
	}
}
