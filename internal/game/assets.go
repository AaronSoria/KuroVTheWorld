package game

import (
	"bytes"
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/images"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type Assets struct {
	PlayerSheet *ebiten.Image
	EnemySheet  *ebiten.Image
	Font        *text.GoTextFaceSource
	HitSound    []byte
}

func LoadAssets() (*Assets, error) {

	img, _, err := image.Decode(bytes.NewReader(images.Runner_png))
	if err != nil {
		return nil, fmt.Errorf("player: %w", err)
	}

	player := ebiten.NewImageFromImage(img)
	if err != nil {
		return nil, fmt.Errorf("player: %w", err)
	}
	return &Assets{PlayerSheet: player}, nil
}
