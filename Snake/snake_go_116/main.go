package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"snake_go/internal/config"
	"snake_go/internal/model"
	"snake_go/internal/ui"
)

func main() {
	cfg := config.Default()
	m := model.New(cfg)
	game := ui.NewGame(cfg, m)

	ebiten.SetWindowSize(cfg.WindowWidth(), cfg.WindowHeight())
	ebiten.SetWindowTitle("Snake")
	ebiten.SetWindowResizable(false)

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
