package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/taquion/kurovtheworld/internal/interfaces"
)

type TitleScene struct {
	next interfaces.Scene
}

func (s *TitleScene) Update() (interfaces.Scene, error) {
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		return NewPlayScene(), nil
	}
	return nil, nil
}

func (s *TitleScene) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0x10, 0x10, 0x18, 0xff})
	ebitenutil.DebugPrint(screen, "MI BEAT 'EM UP\n\nENTER para empezar")
}
