package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/taquion/kurovtheworld/internal/interfaces"
)

const (
	ScreenWidth  = 480
	ScreenHeight = 270
)

type Game struct{ Scene interfaces.Scene }

func (g *Game) Update() error {
	next, err := g.Scene.Update()
	if err != nil {
		return err
	}
	if next != nil {
		g.Scene = next
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) { g.Scene.Draw(screen) }

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}
