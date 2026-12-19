package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/images"
)

const (
	screenWidth  = 480
	screenHeight = 270

	frameWidth  = 32
	frameHeight = 32
	frameOX     = 0
	frameOY     = 32
	frameCount  = 8

	playerW   = 16.0 // ancho del cuerpo en píxeles del mundo
	playerH   = 32.0 // alto
	walkSpeed = 2.0  // velocidad máxima, px/tick
	accel     = 0.5  // fracción de acercamiento a la velocidad objetivo por tick
	friction  = 0.6  // fracción de velocidad que se conserva al soltar (0 = freno seco)
)

// player es el prototipo. (x, y) son LOS PIES: centro en X, suelo en Y.
type player struct {
	x, y   float64 // posición de los pies en el mundo
	vx, vy float64 // velocidad en px/tick
	facing int     // +1 mira a la derecha, -1 a la izquierda
}

func (p *player) update() {
	// 1. Intención: un vector de dirección en [-1, 1] por eje.
	var dx, dy float64
	if ebiten.IsKeyPressed(ebiten.KeyA) || ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
		dx -= 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) || ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
		dx += 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyW) || ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
		dy -= 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) || ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
		dy += 1
	}
	// Normaliza la diagonal para que no sea más rápida que ir recto.
	if dx != 0 && dy != 0 {
		const invSqrt2 = 0.70710678
		dx *= invSqrt2
		dy *= invSqrt2
	}

	// 2. Acelera hacia la velocidad objetivo; al soltar, aplica fricción.
	p.vx += (dx*walkSpeed - p.vx) * accel
	p.vy += (dy*walkSpeed - p.vy) * accel
	if dx == 0 {
		p.vx *= friction
	}
	if dy == 0 {
		p.vy *= friction
	}

	// 3. Integra la posición (en float64, nunca redondeada aquí).
	p.x += p.vx
	p.y += p.vy

	// 4. Orientación: solo cambia si hay intención lateral.
	if dx > 0 {
		p.facing = 1
	} else if dx < 0 {
		p.facing = -1
	}

	// 5. Límites de la pantalla lógica, anclados en los pies.
	p.x = math.Max(playerW/2, math.Min(p.x, screenWidth-playerW/2)) // actualizo la posicion del jugador
	p.y = math.Max(playerH, math.Min(p.y, screenHeight))            // actualizo la posicion del jugador
}

func (p *player) draw(dst *ebiten.Image) {
	// Los pies están en (p.x, p.y). El rectángulo sube playerH y se centra en X.
	// Redondea SOLO al dibujar: así la física sigue siendo suave y el pixel no tiembla.
	x := math.Round(p.x - playerW/2) // actualizo la posicion del jugador con respecto al mapa su tamaño
	y := math.Round(p.y - playerH)   // actualizo la posicion del jugador con respecto al mapa y su tamaño

	//aqui se carga la animacion por defecto solo corre
	img, _, err := image.Decode(bytes.NewReader(images.Runner_png))
	if err != nil {
		log.Fatal(err)
	}
	playerImage := ebiten.NewImageFromImage(img)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(x, y) // aqui se mueve al

	i := int(ebiten.Tick()/5) % frameCount  // aqui se ajusta para la animacion, seleccionado el subimagen
	sx, sy := frameOX+i*frameWidth, frameOY // aqui se ajusta para la animacion, seleccionado el subimagen
	dst.DrawImage(playerImage.SubImage(image.Rect(sx, sy, sx+frameWidth, sy+frameHeight)).(*ebiten.Image), op)

}

type Game struct {
	player player
}

func (g *Game) Update() error {
	if !ebiten.IsFocused() { // no simular sin foco
		return nil
	}
	g.player.update()
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0x18, 0x18, 0x20, 0xff})
	g.player.draw(screen)
	ebitenutil.DebugPrint(screen, fmt.Sprintf(
		"TPS %.0f  FPS %.0f\npies: (%.1f, %.1f)  vel: (%.2f, %.2f)",
		ebiten.ActualTPS(), ebiten.ActualFPS(),
		g.player.x, g.player.y, g.player.vx, g.player.vy))
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	g := &Game{player: player{x: screenWidth / 2, y: screenHeight / 2, facing: 1}}
	ebiten.SetWindowSize(screenWidth*2, screenHeight*2)
	ebiten.SetWindowTitle("Cap 01 — jugador de prueba")
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
