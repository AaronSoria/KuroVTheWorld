package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type InputState struct {
	MoveX, MoveY float64 // [-1, 1]
	Attack       bool
	Heavy        bool
	Jump         bool
	Block        bool
	Pause        bool

	// Bordes: true solo en el tick en que se pulsó.
	AttackPressed bool
	JumpPressed   bool

	// Navegación de menús (bordes y repetición gestionados aparte).
	MenuUp, MenuDown    bool
	MenuLeft, MenuRight bool
	ConfirmPressed      bool
	CancelPressed       bool
}

func readInput() InputState {
	var in InputState
	if ebiten.IsKeyPressed(ebiten.KeyA) || ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
		in.MoveX -= 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) || ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
		in.MoveX += 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyW) || ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
		in.MoveY -= 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) || ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
		in.MoveY += 1
	}
	in.AttackPressed = inpututil.IsKeyJustPressed(ebiten.KeyJ)
	return in
}
