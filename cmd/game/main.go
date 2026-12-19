package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/taquion/kurovtheworld/internal/game"
)

const (
	ScreenWidth  = 480
	ScreenHeight = 270
)

func main() {
	ebiten.SetWindowSize(ScreenWidth*2, ScreenHeight*2)
	ebiten.SetWindowTitle("Cap 02 — arquitectura")
	if err := ebiten.RunGame(&game.Game{Scene: &game.TitleScene{}}); err != nil {
		log.Fatal(err)
	}
}
