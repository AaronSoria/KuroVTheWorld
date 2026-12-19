package interfaces

import "github.com/hajimehoshi/ebiten/v2"

type Scene interface {
	// Update devuelve la siguiente escena, o nil para quedarse en la actual.
	Update() (Scene, error)
	Draw(screen *ebiten.Image)
}
