# 01 — Ebitengine esencial

Antes de diseñar un beat 'em up hay que entender el contrato entre tu juego y el
motor. Ebitengine no es un motor de escenas ni un editor: es una capa fina sobre
gráficos, entrada y audio que llama a tu código en un bucle. Tú eres el dueño del
estado del juego.

## 1. El contrato: `ebiten.Game`

Un juego es cualquier tipo que implemente tres métodos:

```go
type Game interface {
	Update() error
	Draw(screen *ebiten.Image)
	Layout(outsideWidth, outsideHeight int) (int, int)
}
```

```go
type Game struct {
	ticks int
}

func (g *Game) Update() error {
	g.ticks++
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// Aquí solo se dibuja. No se modifica el estado del juego.
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return 480, 270 // resolución lógica del juego
}

func main() {
	if err := ebiten.RunGame(&Game{}); err != nil {
		log.Fatal(err)
	}
}
```

Puntos importantes:

- `Update` actualiza el estado. Es el único sitio donde debe cambiar la lógica.
- `Draw` recibe una imagen que representa la pantalla lógica. Se puede llamar más
  o menos veces que `Update`, y nunca debes asumir una relación 1:1.
- `Layout` devuelve el tamaño lógico de la pantalla. Se llama al arrancar y
  cuando cambia el tamaño de la ventana; no es un sitio para cargar recursos.
- Si `Update` devuelve un error, el bucle termina y `RunGame` devuelve ese error.
  Para una salida limpia (por ejemplo, desde «Salir» en el menú), devuelve
  `ebiten.Termination`: el bucle se detiene y `RunGame` no devuelve error.

### Ticks, frames y por qué no usar `time.Now`

Por defecto Ebitengine ejecuta `Update` 60 veces por segundo (`ebiten.TPS()`), y
`Draw` tantas veces como permita la pantalla y VSync. A esto se le llama *fixed
timestep*: la lógica avanza en pasos discretos y reproducibles.

```go
const ticksPerSecond = 60

func (g *Game) Update() error {
	g.ticks++
	return nil
}
```

No uses `time.Now()` ni `time.Sleep` para animar. Si necesitas segundos:

```go
dt := 1.0 / float64(ebiten.TPS())
```

Pero para un beat 'em up es mejor pensar en ticks: «este golpe tarda 4 ticks en
activar, 2 en golpear y 8 en recuperarse». Es más fácil de ajustar, de testear y
de reproducir. Puedes cambiar `ebiten.SetTPS(60)` si necesitas otra cadencia, pero
60 es la referencia y muchos juegos del género están diseñados a 60.

`ebiten.Tick()` devuelve un contador global que avanza una vez por `Update`.
Úsalo para animaciones puramente visuales o para temporizadores que no formen
parte de la simulación; para el combate, lleva tus propios contadores.

### El bucle completo, en orden

En cada tick, Ebitengine hace algo parecido a esto:

1. Actualiza el estado de teclado, ratón, gamepads y táctil.
2. Llama a `Update`.
3. Si toca dibujar, llama a `Draw` con la pantalla lógica.
4. Presenta la imagen en la ventana.

Consecuencias:

- El input que lees en `Update` es el del tick actual.
- Un `Draw` puede ocurrir después de varios `Update`, o entre dos.
- No guardes punteros a la pantalla ni a imágenes temporales fuera de `Draw`.

## 2. Resolución lógica, ventana y píxeles

Separa siempre dos tamaños:

- **Tamaño lógico**: el que devuelve `Layout`. Define la cámara, el HUD y las
  proporciones. Ejemplo: 480×270 (16:9) o 320×180.
- **Tamaño de ventana**: píxeles reales en pantalla. Ejemplo: 960×540 (×2).

```go
const (
	screenWidth  = 480
	screenHeight = 270
)

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth*2, screenHeight*2)
	ebiten.SetWindowTitle("Mi beat 'em up")
	// ...
}
```

Para pixel art:

- Usa un `Layout` fijo y escala la ventana por múltiplos enteros (×2, ×3, ×4).
- Deja `Filter` en `ebiten.FilterNearest` (es el valor por defecto).
- Redondea posiciones de cámara y de sprite a píxeles enteros al dibujar, o
  verás temblor y píxeles borrosos.
- No dibujes a resoluciones intermedias y escales después sin necesidad.

Si quieres una ventana redimensionable, `ebiten.SetWindowResizingMode` permite
distintos modos. Decide pronto si el juego admite resize; cambia cómo calculas la
escala y el letterboxing.

## 3. Coordenadas y `GeoM`

El origen `(0, 0)` está en la esquina superior izquierda. `X` crece a la derecha
e `Y` hacia abajo. Un píxel lógico ocupa el cuadrado `[x, x+1) × [y, y+1)`.

Para dibujar se usa una matriz `ebiten.GeoM`. Las transformaciones se aplican en
el orden en que se llaman:

```go
op := &ebiten.DrawImageOptions{}
op.GeoM.Scale(2, 2)      // 1. escala
op.GeoM.Translate(100, 50) // 2. traslada
screen.DrawImage(sprite, op)
```

El resultado es «escala el sprite y luego colócalo en (100, 50)». Si inviertes el
orden, la traslación también se escala.

Las operaciones más usadas:

```go
op.GeoM.Reset()                 // identidad
op.GeoM.Translate(x, y)         // mover
op.GeoM.Scale(sx, sy)           // escalar (negativo = espejo)
op.GeoM.Rotate(radianes)        // rotar en sentido horario
op.GeoM.Concat(otra)            // componer otra matriz
```

Para dibujar un sprite centrado en los pies (lo usaremos en el capítulo 03):

```go
w := float64(frame.Bounds().Dx())
h := float64(frame.Bounds().Dy())

op := &ebiten.DrawImageOptions{}
op.GeoM.Translate(-w/2, -h) // origen en el centro de los pies
op.GeoM.Scale(sx, sy)       // escala respecto a ese origen
op.GeoM.Translate(screenX, screenY)
screen.DrawImage(frame, op)
```

`GeoM` no modifica la imagen: solo transforma cómo se proyecta al dibujarla.

Ese bloque es la versión *con sprite*, que usarás en el capítulo 03. En este
capítulo el jugador es un rectángulo y no necesita `GeoM`: anclar los pies es
solo restar `ancho/2` en X y `alto` en Y al dibujar (lo verás en la sección 9).
La idea de «el origen son los pies» es idéntica en ambos casos; lo único que
cambia es si pintas un rectángulo o un `frame`.

## 4. Imágenes

> **Lee esto antes de copiar nada.** Esta sección es la *referencia de la API de
> imágenes*: la necesitarás a partir del [capítulo 03](03-sprites-animacion.md),
> cuando tu personaje pase de ser un rectángulo a un sprite animado. En el
> **ejercicio de este capítulo todavía no cargas ningún sprite**: el jugador es
> un rectángulo dibujado con `vector` (ver el ejemplo completo de la sección 9).
> El orden del género es siempre el mismo: *primero que se mueva, después que se
> vea bien*. Puedes saltarte esta sección en la primera lectura y volver en el
> capítulo 03.

### Crear y cargar

```go
// Imagen vacía (útil para capas y efectos).
layer := ebiten.NewImage(480, 270)

// Desde un image.Image de la biblioteca estándar.
img, _, err := image.Decode(reader)
if err != nil {
	return err
}
tex := ebiten.NewImageFromImage(img)
```

En un juego real, carga una sola vez al arrancar, no en cada `Draw`:

```go
//go:embed assets/player.png
var playerPNG []byte

func loadImage(data []byte) (*ebiten.Image, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return ebiten.NewImageFromImage(img), nil
}
```

`//go:embed` incrusta los assets en el binario. Es cómodo para distribuir y evita
rutas relativas frágiles. Para assets grandes o mods, carga desde disco.

### Subimágenes y sprite sheets

Una subimagen comparte píxeles con la original y se dibuja como una imagen
pequeña: su esquina superior izquierda es `(0, 0)` para fines de dibujo, aunque
`Bounds().Min` no sea cero.

```go
sheet := loadSheet()
frameRect := image.Rect(32*3, 0, 32*4, 48)
frame := sheet.SubImage(frameRect).(*ebiten.Image)

op := &ebiten.DrawImageOptions{}
screen.DrawImage(frame, op) // dibuja el frame en (0, 0)
```

No uses `Bounds().Min` para posicionar el frame; usa el ancho y alto
(`Bounds().Dx()`, `Bounds().Dy()`) y tu propia posición.

### Dibujar

```go
op := &ebiten.DrawImageOptions{}
op.GeoM.Translate(10, 20)
op.ColorScale.ScaleAlpha(0.5) // semitransparente
op.Filter = ebiten.FilterNearest
screen.DrawImage(sprite, op)
```

- `DrawImage` mezcla la fuente sobre el destino; no borra el fondo.
- La pantalla se limpia automáticamente cada frame por defecto. Si necesitas
  acumular, usa una imagen aparte o `ebiten.SetScreenClearedEveryFrame(false)`.
- `ColorScale` multiplica los canales. Es la forma barata de tintar o atenuar.
- `ColorScale` se aplica a colores con alfa premultiplicado; para operaciones de
  color más complejas, `colorm` o un shader.

### Render offscreen

```go
if g.worldLayer == nil {
	g.worldLayer = ebiten.NewImage(screenWidth, screenHeight)
}
g.worldLayer.Clear()
drawWorld(g.worldLayer)
screen.DrawImage(g.worldLayer, nil)
```

Úsalo cuando necesites un efecto de capa completa (desenfoque, oscurecer el
mundo tras un menú, capturas). No crees una imagen offscreen por entidad ni por
frame; es una de las causas más comunes de caídas de rendimiento.

## 5. Entrada

### Teclado y ratón

```go
if ebiten.IsKeyPressed(ebiten.KeyA) {
	// mantener
}
if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
	// solo en el primer Update tras pulsar
}
if inpututil.IsKeyJustReleased(ebiten.KeySpace) {
	// solo en el primer Update tras soltar
}
if d := inpututil.KeyPressDuration(ebiten.KeySpace); d > 0 {
	// duración en ticks
}
```

`IsKeyJustPressed` está pensado para `Update`. No lo llames desde `Draw` ni desde
una goroutine.

Ratón:

```go
x, y := ebiten.CursorPosition()
if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) { /* ... */ }
if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) { /* ... */ }
```

### Gamepads

```go
ids := ebiten.AppendGamepadIDs(nil)
for _, id := range ids {
	h := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickHorizontal)
	v := ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickVertical)
	_ = h
	_ = v

	if ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonRightBottom) {
		// botón inferior (A en Xbox, cruz en PlayStation)
	}
	if inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonRightBottom) {
		// recién pulsado
	}
}
```

El mapeo estándar evita depender de la marca del mando. Comprueba siempre los IDs
en cada `Update`: los mandos se conectan y desconectan en caliente. Aplica una
zona muerta al stick (por ejemplo, 0.2) para evitar deriva.

### Zona muerta y normalización

```go
func applyDeadzone(v, deadzone float64) float64 {
	if math.Abs(v) < deadzone {
		return 0
	}
	// Reescala el resto para que el rango útil siga siendo [-1, 1].
	sign := 1.0
	if v < 0 {
		sign = -1
	}
	return sign * (math.Abs(v) - deadzone) / (1 - deadzone)
}
```

### Buffer de input

En un beat 'em up, pulsar un botón unos ticks antes de poder actuar debe contar.
No lo implementes con `IsKeyJustPressed` en el momento del ataque; guarda la
intención:

```go
type InputBuffer struct {
	attackTick int64 // último tick en que se pulsó atacar
	window     int64 // ticks de validez
}

func (b *InputBuffer) Pressed(now int64) {
	b.attackTick = now
}

func (b *InputBuffer) ConsumeAttack(now int64) bool {
	if now-b.attackTick <= b.window {
		b.attackTick = -1000 // consumido
		return true
	}
	return false
}
```

Este patrón se desarrolla en el capítulo 05.

## 6. Ventana, foco y pausa

- `ebiten.IsFocused()` indica si la ventana tiene foco. Es habitual pausar el
  juego o bajar el volumen cuando se pierde.
- `ebiten.SetCursorMode` permite ocultar el cursor.
- `ebiten.SetWindowTitle`, `SetWindowIcon`, `SetWindowSize`.
- En móvil y navegador hay eventos de suspensión; Ebitengine pausa el audio y el
  bucle. No asumas que el tiempo real transcurrido coincide con los ticks.

Para una pausa real, detén la simulación, no el bucle: sigue llamando a `Draw`
para mostrar el menú y sigue leyendo input para reanudar.

## 7. Depuración

Lo mínimo:

```go
import "github.com/hajimehoshi/ebiten/v2/ebitenutil"

func (g *Game) Draw(screen *ebiten.Image) {
	// ...
	ebitenutil.DebugPrint(screen, fmt.Sprintf(
		"TPS: %.1f  FPS: %.1f\nentidades: %d",
		ebiten.ActualTPS(), ebiten.ActualFPS(), len(g.entities),
	))
}
```

Para cajas de colisión y estados, dibuja rectángulos con `vector`:

```go
import "github.com/hajimehoshi/ebiten/v2/vector"

vector.StrokeRect(screen, x, y, w, h, 1, color.RGBA{0xff, 0, 0, 0xff}, false)
```

Consejos:

- Alterna el modo debug con una tecla (F1) y no lo dejes siempre activo.
- Muestra estado, tick de ataque, vida, invulnerabilidad y número de entidades.
- Para inspeccionar el render real, ejecuta con `-tags=ebitenginedebug`; el motor
  imprime las comandos de dibujo internos.
- Si el juego va lento, mide antes de optimizar: `ActualTPS` y `ActualFPS` suelen
  delatar si el problema está en `Update` o en `Draw`.

## 8. Errores frecuentes

| Síntoma | Causa probable |
|---|---|
| El personaje se mueve distinto en otro monitor | Lógica atada a frames de `Draw` o a tiempo real |
| La animación va a saltos | Usar `time.Now()` o acumular floats sin redondear |
| El input «se pierde» | Leer `JustPressed` en `Draw` o consumirlo dos veces |
| Todo va lento tras un rato | Crear imágenes, slices o fuentes en cada frame |
| El pixel art se ve borroso | Escala no entera o `FilterLinear` |
| El juego se estira raro al redimensionar | `Layout` mal definido o falta letterboxing |
| Los sprites tiemblan | Posiciones/cámara fraccionarias dibujadas sin redondear |
| El juego sigue en segundo plano | No comprobar `ebiten.IsFocused()` |

## 9. Ejemplo completo: el jugador de prueba (un rectángulo)

Todo lo anterior —bucle, `GeoM`, resolución lógica, input, `vector`, `DebugPrint`—
se junta aquí en un ejemplo que **sí puedes ejecutar**. Es el punto de partida del
ejercicio: en vez de inventarlo desde cero, escríbelo, entiéndelo y amplíalo.

La idea central: el jugador es un rectángulo cuyo origen son **los pies** (el punto
centro-abajo), igual que será un sprite más adelante. La posición vive en `float64`
(precisión para la física) y solo se **redondea al dibujar**. La lógica de
movimiento de este `update` es la que seguirás usando en los capítulos siguientes;
lo único que cambiará en el capítulo 03 es el `draw`, que pasará de pintar un
rectángulo a pintar un `frame` anclado por los pies (sección 3).

```go
package main

import (
	"image/color"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 480
	screenHeight = 270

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
	p.x = math.Max(playerW/2, math.Min(p.x, screenWidth-playerW/2))
	p.y = math.Max(playerH, math.Min(p.y, screenHeight))
}

func (p *player) draw(dst *ebiten.Image) {
	// Los pies están en (p.x, p.y). El rectángulo sube playerH y se centra en X.
	// Redondea SOLO al dibujar: así la física sigue siendo suave y el pixel no tiembla.
	x := math.Round(p.x - playerW/2)
	y := math.Round(p.y - playerH)
	vector.DrawFilledRect(dst, float32(x), float32(y), playerW, playerH,
		color.RGBA{0x4a, 0xa3, 0xff, 0xff}, false)
	// Un punto blanco en el borde hacia el que mira: hace visible `facing`.
	eyeX := x + playerW/2 + float64(p.facing)*(playerW/2-2)
	vector.DrawFilledRect(dst, float32(eyeX), float32(y)+5, 2, 2,
		color.RGBA{0xff, 0xff, 0xff, 0xff}, false)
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
```

> El ejemplo usa `fmt.Sprintf`; añade `"fmt"` a los imports al escribirlo (lo dejé
> fuera a propósito para que el compilador te obligue a leer el código, no a
> pegarlo). Compila con `go run .` y, si algo falla, lee el error antes de buscar
> ayuda: casi siempre es un import o un tipo `float32` vs `float64`.

Fíjate en lo que **no** hay todavía: ni imágenes, ni `embed`, ni estados, ni
colisiones. Es a propósito. Un rectángulo que se mueve bien enseña más que un
sprite bonito que responde mal, y este `update` es el esqueleto que el resto de la
guía va vistiendo.

## 10. Ejercicio del capítulo

Parte del ejemplo de la sección 9 y **amplíalo** (escríbelo tú, no lo pegues):

1. Arráncalo tal cual y confirma: 480×270 lógico, 960×540 real, el rectángulo se
   mueve con WASD y flechas, y el punto blanco cambia de lado al girar.
2. Juega con `accel` y `friction` hasta que el deslizamiento al soltar la tecla te
   guste. Anota qué valores elegiste y por qué (es tu primer «game feel»).
3. Añade un segundo rectángulo que sea un **obstáculo** fijo; dibuja su caja con
   `vector.StrokeRect` en otro color.
4. Impide que el jugador lo atraviese (basta con separar las cajas en X e Y por
   ahora; la resolución buena llega en el capítulo 04). Observa qué se siente mal:
   eso motiva el capítulo 04.
5. Añade un toggle de debug con `inpututil.IsKeyJustPressed(ebiten.KeyF1)` que
   muestre u oculte el texto de `DebugPrint` y la caja del obstáculo.
6. Confirma que el movimiento se siente **igual** si cambias el tamaño de la
   ventana (ahí se nota si tu lógica depende de `Draw` o de los ticks).

Criterio de aceptación: el movimiento se siente igual a cualquier tamaño de
ventana; la posición mostrada en pantalla coincide con la caja dibujada; y puedes
explicar, sin mirar el código, por qué la posición es `float64` pero el dibujo se
redondea.

## 11. Referencias

- Interfaz `Game`, bucle, TPS: `run.go`, `gameforui.go`.
- Matrices: `geom.go`.
- Imágenes, subimágenes y opciones: `image.go`.
- Entrada: `input.go`, `inpututil/`.
- Ventana: `window.go`, `run.go`.
- Ejemplos: `examples/platformer`, `examples/camera`, `examples/animation`.
- Documentación: <https://pkg.go.dev/github.com/hajimehoshi/ebiten/v2>
