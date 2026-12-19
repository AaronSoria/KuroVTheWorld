package game

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/taquion/kurovtheworld/internal/interfaces"
)

type PlayScene struct {
	world  *World
	paused bool
	player *player
	next   interfaces.Scene
}

func NewPlayScene() *PlayScene {
	return &PlayScene{world: NewWorld(),
		player: NewPlayer(ScreenWidth/2, ScreenHeight/2, 1)}
}

func (s *PlayScene) Update() (interfaces.Scene, error) {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		s.paused = !s.paused // pausa = detener la simulación, no el bucle
	}
	if !s.paused {
		s.world.Update(readInput())
		s.player.update()
	}
	return nil, nil
}

func (s *PlayScene) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0x14, 0x16, 0x1c, 0xff})
	w := s.world
	player := s.player
	vector.StrokeRect(screen, float32(w.MinX), float32(w.MinY),
		float32(w.MaxX-w.MinX), float32(w.MaxY-w.MinY), 1,
		color.RGBA{0x30, 0x60, 0x30, 0xff}, false)

	for _, e := range w.Entities {
		if e.Team == TeamPlayer {
			player.draw(screen)
		}
		if e.Team == TeamEnemy {
			clr := color.RGBA{0x4a, 0xa3, 0xff, 0xff}
			clr = color.RGBA{0xff, 0x5a, 0x5a, 0xff}
			vector.StrokeRect(screen, float32(e.X-e.W/2), float32(e.Y-e.D/2),
				float32(e.W), float32(e.D), 1, clr, false)
		}
	}

	msg := fmt.Sprintf("WASD mover  ESC pausa\ntick=%d  jugador (%.0f, %.0f)",
		w.Tick, w.Player.X, w.Player.Y)
	if s.paused {
		msg += "\n\n== PAUSA =="
	}
	ebitenutil.DebugPrint(screen, msg)
}
