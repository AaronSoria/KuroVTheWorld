# 04 — Espacio, movimiento y colisiones

El beat 'em up es un juego 2D que simula un plano con profundidad. Si confundes
los ejes, todo lo demás se complica: los golpes no conectan, los personajes se
tapan mal y las sombras flotan. Este capítulo fija el modelo espacial y las
colisiones mínimas.

> **De dónde venimos.** En el capítulo 01 el jugador era un rectángulo con una
> posición `(x, y)` en los pies. Aquí esa misma posición pasa a vivir en un plano
> con profundidad y gana un *cuerpo* (una caja `AABB` alrededor de los pies). El
> movimiento que escribiste no se tira: se le añaden paredes, una franja caminable
> y empuje entre cuerpos. Como siempre en la guía, todo esto se prueba **con
> rectángulos antes que con sprites**: las cajas son el juego real; el dibujo
> bonito llega después. El ejemplo de la sección 10 junta todas estas piezas en un
> programa que puedes ejecutar.

## 1. El modelo 2.5D

Usa tres coordenadas:

```text
X: lateral. + derecha.
Y: profundidad del suelo. + hacia la cámara (abajo en pantalla).
Z: altura sobre el suelo. + arriba.
```

La pantalla proyecta:

```text
screenX = worldX - cameraX
screenY = worldY - worldZ - cameraY
```

```go
type Vec3 struct {
	X float64
	Y float64
	Z float64
}
```

Consecuencias:

- Caminar por la acera cambia `X`; acercarse o alejarse cambia `Y`.
- Saltar cambia `Z`, no `Y`. La sombra se queda en `(X, Y)`.
- La profundidad visual de un personaje es su `Y` de los pies, no su `Z`.
- Un proyectil puede volar (`Z > 0`) y seguir teniendo una `Y` de suelo.

La zona jugable es una banda:

```go
type Bounds struct {
	MinX, MaxX float64
	MinY, MaxY float64
}
```

`MinY/MaxY` definen la profundidad por la que se puede caminar. Si el escenario
tiene una acera y una calzada, puedes modelarlas como dos bandas o como una sola
con decorado. Para el primer nivel, una banda es suficiente.

## 2. Cuerpo, hurtbox y hitbox

No uses la imagen para colisionar. Define cajas explícitas:

```go
type AABB struct {
	MinX, MinY float64
	MaxX, MaxY float64
}

func (a AABB) Overlaps(b AABB) bool {
	return a.MinX < b.MaxX && b.MinX < a.MaxX &&
		a.MinY < b.MaxY && b.MinY < a.MaxY
}

func (a AABB) Width() float64  { return a.MaxX - a.MinX }
func (a AABB) Height() float64 { return a.MaxY - a.MinY }
```

### Cuerpo físico

El cuerpo ocupa un rectángulo en el plano `X/Y`, centrado en los pies:

```go
type Box struct {
	Width  float64 // ancho lateral
	Depth  float64 // profundidad
	Height float64
}

func (e *Entity) BodyBox() AABB {
	hw := e.Body.Width / 2
	hd := e.Body.Depth / 2
	return AABB{
		MinX: e.Pos.X - hw, MaxX: e.Pos.X + hw,
		MinY: e.Pos.Y - hd, MaxY: e.Pos.Y + hd,
	}
}
```

`Depth` suele ser pequeño (16–24 px) para que los personajes puedan alinearse.
Si es igual al ancho, el juego se siente «cuadrado» y cuesta colocarse delante de
un enemigo.

### Hurtbox

La hurtbox es la zona donde te pueden golpear. Normalmente coincide con el cuerpo,
a veces un poco más generosa:

```go
func (e *Entity) Hurtbox() AABB {
	b := e.BodyBox()
	const margin = 2.0
	b.MinX -= margin
	b.MaxX += margin
	b.MinY -= margin / 2
	b.MaxY += margin / 2
	return b
}
```

No la hagas gigante «para que sea más fácil acertar»: el jugador lo nota y el
combate pierde precisión. Ajusta con debug visible.

### Hitbox

Una hitbox pertenece a un ataque y se define relativa a los pies:

```go
type Hitbox struct {
	OffsetX float64 // centro lateral respecto a los pies
	OffsetY float64 // centro de profundidad respecto a los pies
	Width   float64
	Depth   float64
	ZMin    float64 // altura mínima, relativa al suelo
	ZMax    float64 // altura máxima
}
```

```go
func (h Hitbox) World(e *Entity) AABB {
	cx := e.Pos.X + h.OffsetX*float64(e.Facing) // el offset se espeja
	cy := e.Pos.Y + h.OffsetY
	return AABB{
		MinX: cx - h.Width/2, MaxX: cx + h.Width/2,
		MinY: cy - h.Depth/2, MaxY: cy + h.Depth/2,
	}
}
```

Si el personaje salta, la hitbox sube con él. Para eso, la comprobación en `Z`
suma `e.Pos.Z`:

```go
func overlapsZ(a *Entity, h Hitbox, b *Entity) bool {
	aMin := h.ZMin + a.Pos.Z
	aMax := h.ZMax + a.Pos.Z
	bMin := b.Pos.Z
	bMax := b.Pos.Z + b.Body.Height
	return aMin < bMax && bMin < aMax
}
```

Sin la comprobación en `Z`, un ataque aéreo golpearía a alguien que está en el
suelo detrás de él. Para el primer prototipo puedes ignorar `Z` en los golpes
básicos, pero los saltos y los proyectiles la necesitan.

## 3. Movimiento

### Velocidad en píxeles por tick

Elige una unidad y sé consistente. Recomiendo píxeles por tick:

```go
const (
	walkSpeed  = 2.5  // 150 px/s a 60 TPS
	depthSpeed = 2.0  // 120 px/s
)
```

Movimiento diagonal normalizado:

```go
func moveInput(in InputState) (dx, dy float64) {
	dx = in.MoveX
	dy = in.MoveY
	l := math.Hypot(dx, dy)
	if l > 1 {
		dx /= l
		dy /= l
	}
	return dx, dy
}
```

Sin normalizar, moverse en diagonal es un 41 % más rápido. Es un bug clásico y
muy visible en un beat 'em up.

### Integración y límites

```go
func (w *World) moveEntity(e *Entity, dx, dy float64) {
	e.Pos.X += dx * e.WalkSpeedX
	e.Pos.Y += dy * e.WalkSpeedY
	w.clampToBounds(e)
}

func (w *World) clampToBounds(e *Entity) {
	hw := e.Body.Width / 2
	hd := e.Body.Depth / 2
	e.Pos.X = math.Max(w.Bounds.MinX+hw, math.Min(w.Bounds.MaxX-hw, e.Pos.X))
	e.Pos.Y = math.Max(w.Bounds.MinY+hd, math.Min(w.Bounds.MaxY-hd, e.Pos.Y))
}
```

### Aceleración y fricción

Para un beat 'em up clásico, el movimiento suele ser casi instantáneo. Si quieres
inercia:

```go
const (
	accel = 0.8
	friction = 0.6
)

func approach(v, target, step float64) float64 {
	if v < target {
		return math.Min(v+step, target)
	}
	return math.Max(v-step, target)
}

e.Vel.X = approach(e.Vel.X, targetX, accel)
e.Vel.X *= friction
```

La fricción debe aplicarse con cuidado: si multiplicas cada tick, la velocidad
nunca llega a cero. Corta a cero por debajo de un umbral.

### Saltos

```go
const gravity = 0.35 // px/tick²

func (w *World) updateJump(e *Entity) {
	if e.Pos.Z <= 0 && e.Vel.Z <= 0 {
		e.Pos.Z = 0
		e.Vel.Z = 0
		return
	}
	e.Vel.Z -= gravity
	e.Pos.Z += e.Vel.Z
	if e.Pos.Z <= 0 {
		e.Pos.Z = 0
		e.Vel.Z = 0
		// aterrizaje: polvo, sonido, transición de estado
	}
}
```

Con `Z` positivo hacia arriba, la gravedad resta. El movimiento lateral en el aire
puede ser libre o limitado; decide y documenta la regla. Un beat 'em up suele
permitir cierto control aéreo, pero no tanto como un plataformas.

## 4. Colisiones con el escenario

Modela paredes y obstáculos como AABB en el plano del suelo:

```go
type Wall struct {
	Box AABB
}
```

Resuelve **eje por eje** para que el personaje se deslice en lugar de quedarse
pegado:

```go
func (w *World) moveWithWalls(e *Entity, dx, dy float64) {
	// Eje X.
	e.Pos.X += dx
	for _, wall := range w.Walls {
		if !e.BodyBox().Overlaps(wall.Box) {
			continue
		}
		if dx > 0 {
			e.Pos.X = wall.Box.MinX - e.Body.Width/2
		} else if dx < 0 {
			e.Pos.X = wall.Box.MaxX + e.Body.Width/2
		}
	}

	// Eje Y.
	e.Pos.Y += dy
	for _, wall := range w.Walls {
		if !e.BodyBox().Overlaps(wall.Box) {
			continue
		}
		if dy > 0 {
			e.Pos.Y = wall.Box.MinY - e.Body.Depth/2
		} else if dy < 0 {
			e.Pos.Y = wall.Box.MaxY + e.Body.Depth/2
		}
	}
}
```

Detalles:

- Con varias paredes, el bucle puede resolver una y entrar en otra; repite si tu
  escenario tiene esquinas complicadas.
- Usa un `epsilon` (0.01) al colocar para evitar que `Overlaps` siga siendo cierto
  por error de coma flotante.
- No resuelvas X e Y a la vez: perderías el deslizamiento.
- Si la velocidad es mayor que el grosor de la pared, el personaje la atraviesa
  (*tunneling*). Limita la velocidad o subdivide el movimiento en pasos.

## 5. Colisión entre personajes

Que dos cuerpos ocupen el mismo espacio se ve mal y rompe la lectura. Una
separación suave (empuje) es suficiente:

```go
func (w *World) separateBodies() {
	for i := 0; i < len(w.Entities); i++ {
		a := w.Entities[i]
		if !a.Alive {
			continue
		}
		for j := i + 1; j < len(w.Entities); j++ {
			b := w.Entities[j]
			if !b.Alive || a.Team == b.Team && !a.SolidWithAllies {
				continue
			}
			aBox, bBox := a.BodyBox(), b.BodyBox()
			if !aBox.Overlaps(bBox) {
				continue
			}
			// Si uno está muy alto, no lo empujes contra el del suelo.
			if a.Pos.Z > a.Body.Height || b.Pos.Z > b.Body.Height {
				continue
			}

			overlapX := math.Min(aBox.MaxX, bBox.MaxX) - math.Max(aBox.MinX, bBox.MinX)
			overlapY := math.Min(aBox.MaxY, bBox.MaxY) - math.Max(aBox.MinY, bBox.MinY)
			if overlapX <= 0 || overlapY <= 0 {
				continue
			}

			if overlapX < overlapY {
				push := overlapX / 2
				if a.Pos.X < b.Pos.X {
					a.Pos.X -= push
					b.Pos.X += push
				} else {
					a.Pos.X += push
					b.Pos.X -= push
				}
			} else {
				push := overlapY / 2
				if a.Pos.Y < b.Pos.Y {
					a.Pos.Y -= push
					b.Pos.Y += push
				} else {
					a.Pos.Y += push
					b.Pos.Y -= push
				}
			}
		}
	}
}
```

Consideraciones:

- Aplica la separación **después** del movimiento intencional y **antes** de
  detectar golpes, para que las cajas reflejen la posición final.
- Vuelve a limitar a los bordes del escenario después de empujar. Si no, puedes
  sacar a alguien de la zona jugable.
- Si los centros coinciden exactamente, elige el eje X y un signo determinista
  por `ID`; si no, el resultado depende del orden.
- Decide si los aliados se empujan. En un beat 'em up cooperativo suele ser sí,
  con menos fuerza, para evitar solapamientos.
- Los enemigos que están cayendo o muertos pueden dejar de colisionar.

### Alternativa: empuje solo al jugador

Si te resulta frustrante que los enemigos te desplacen, puedes empujar solo al
enemigo y tratar al jugador como «pesado». Es una decisión de diseño; lo
importante es que sea consistente y se sienta bien.

## 6. Detección de golpes

La detección ocurre solo en los ticks activos del ataque:

```go
func (w *World) collectHits() []Hit {
	var hits []Hit
	for _, attacker := range w.Entities {
		if !attacker.Alive || attacker.State != StateAttack || attacker.Move == nil {
			continue
		}
		if !attacker.Move.IsActive(attacker.MoveTick) {
			continue
		}
		for _, target := range w.Entities {
			if target == attacker || !target.Alive || target.Team == attacker.Team {
				continue
			}
			if _, ok := attacker.HitTargets[target.ID]; ok {
				continue // ya golpeado por este ataque
			}
			hb := attacker.Move.Hitbox
			if !hb.World(attacker).Overlaps(target.Hurtbox()) {
				continue
			}
			if !overlapsZ(attacker, hb, target) {
				continue
			}
			hits = append(hits, Hit{Attacker: attacker, Target: target, Move: attacker.Move})
		}
	}
	return hits
}
```

Puntos clave:

- `HitTargets` se reinicia al empezar un ataque nuevo, no al cambiar de frame.
- Un ataque con dos hitboxes (puñetazo y patada) puede golpear a dos enemigos,
  pero cada uno una sola vez. Si quieres golpes multi-hit, usa una clave
  `(targetID, hitIndex)` o incrementa un contador de hits permitidos.
- La hitbox y la hurtbox se comprueban en el plano y en `Z`.
- No apliques daño aquí: recopila y resuelve después (capítulo 05).

## 7. Debug visual

Dibuja las cajas en espacio de pantalla, después de la cámara:

```go
func drawFloorBox(dst *ebiten.Image, b AABB, cam Camera, clr color.Color) {
	x := float32(b.MinX - cam.X)
	y := float32(b.MinY - cam.Y)
	w := float32(b.MaxX - b.MinX)
	h := float32(b.MaxY - b.MinY)
	vector.StrokeRect(dst, x, y, w, h, 1, clr, false)
}
```

Códigos de color útiles:

| Caja | Color |
|---|---|
| Cuerpo/hurtbox | azul |
| Hitbox activa | rojo |
| Pared/obstáculo | amarillo |
| Zona caminable | verde tenue |

Para `Z`, dibuja una barra vertical desde `(X, Y-Z)` hasta `(X, Y)` o un rectángulo
en la posición proyectada. No intentes renderizar un cubo 3D perfecto; con dos
vistas (planta y lateral) es suficiente para depurar.

## 8. Rendimiento y estructura

Con menos de 50 personajes, la comprobación `O(n²)` es despreciable. No añadas
un quadtree por moda. Si el juego crece:

1. Descarta por `X` antes de comprobar `Y` y `Z`.
2. Ordena por `X` y usa una ventana deslizante.
3. Solo entonces considera una rejilla espacial.

La detección de golpes ocurre únicamente en frames activos, así que el coste real
suele ser menor de lo que parece.

## 9. Errores frecuentes

| Síntoma | Causa probable |
|---|---|
| Los golpes no conectan aunque se toquen | Hitbox relativa mal espejada o `Z` mal sumado |
| El personaje atraviesa paredes | Resolución en los dos ejes a la vez o tunneling |
| Se queda pegado a la pared | No resolver por ejes separados |
| Los personajes se solapan | Falta separación o se aplica antes del movimiento |
| La diagonal es más rápida | Falta normalizar el vector |
| El salto golpea a quien está detrás | `Z` ignorado en la hitbox |
| El enemigo tiembla al empujar | Dos empujes por tick o falta de epsilon |
| La sombra flota | Se usó `Z` como posición de suelo |

## 10. Ejemplo completo: cajas que se tocan

Este programa reúne el modelo espacial del capítulo: un jugador (con cuerpo
`AABB`) que camina por una franja, se desliza contra una pared y empuja a un
enemigo sin solaparse. Es el `update` del capítulo 01 con tres piezas nuevas —
`AABB.Overlaps`, deslizamiento eje por eje y separación de cuerpos— y **se
ejecuta tal cual**. Todo se dibuja como cajas: esa es la vista «de planta» con la
que depurarás el resto del juego.

```go
package main

import (
	"fmt"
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

	walkSpeed  = 2.5 // px/tick en X
	depthSpeed = 2.0 // px/tick en Y (profundidad)
)

// AABB es una caja alineada a los ejes en el plano del suelo (X lateral, Y profundidad).
type AABB struct{ MinX, MinY, MaxX, MaxY float64 }

func (a AABB) Overlaps(b AABB) bool {
	return a.MinX < b.MaxX && b.MinX < a.MaxX && a.MinY < b.MaxY && b.MinY < a.MaxY
}

// entity: (x, y) son los PIES. w es el ancho lateral del cuerpo; d, su profundidad.
type entity struct {
	x, y   float64
	vx, vy float64
	w, d   float64
	facing int
}

func (e *entity) body() AABB {
	hw, hd := e.w/2, e.d/2
	return AABB{e.x - hw, e.y - hd, e.x + hw, e.y + hd}
}

// band es la franja caminable (profundidad mínima y máxima del suelo).
type band struct{ minY, maxY float64 }

type Game struct {
	player entity
	enemy  entity
	wall   AABB
	band   band
	debug  bool
}

func newGame() *Game {
	return &Game{
		player: entity{x: 120, y: 200, w: 16, d: 14, facing: 1},
		enemy:  entity{x: 300, y: 200, w: 16, d: 14, facing: -1},
		wall:   AABB{MinX: 220, MinY: 150, MaxX: 240, MaxY: 230},
		band:   band{minY: 150, maxY: 250},
	}
}

func (g *Game) Update() error {
	if !ebiten.IsFocused() {
		return nil
	}
	// Mismo input que en el capítulo 01, ahora en el plano X/Y del suelo.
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
	// Normaliza la diagonal (si no, es un 41 % más rápida).
	if l := math.Hypot(dx, dy); l > 1 {
		dx, dy = dx/l, dy/l
	}
	if dx > 0 {
		g.player.facing = 1
	} else if dx < 0 {
		g.player.facing = -1
	}

	// 1. Mueve con deslizamiento contra la pared, eje por eje.
	g.moveWithWall(&g.player, dx*walkSpeed, dy*depthSpeed)
	// 2. Limita a la franja caminable y a la pantalla.
	g.clamp(&g.player)
	g.clamp(&g.enemy)
	// 3. Separa cuerpos que se solapan (empuje suave).
	g.separate(&g.player, &g.enemy)
	g.clamp(&g.player)
	g.clamp(&g.enemy)
	return nil
}

func (g *Game) moveWithWall(e *entity, dx, dy float64) {
	const eps = 0.01
	e.x += dx
	if e.body().Overlaps(g.wall) {
		if dx > 0 {
			e.x = g.wall.MinX - e.w/2 - eps
		} else if dx < 0 {
			e.x = g.wall.MaxX + e.w/2 + eps
		}
	}
	e.y += dy
	if e.body().Overlaps(g.wall) {
		if dy > 0 {
			e.y = g.wall.MinY - e.d/2 - eps
		} else if dy < 0 {
			e.y = g.wall.MaxY + e.d/2 + eps
		}
	}
}

func (g *Game) clamp(e *entity) {
	hw := e.w / 2
	e.x = math.Max(hw, math.Min(screenWidth-hw, e.x))
	e.y = math.Max(g.band.minY, math.Min(g.band.maxY, e.y))
}

func (g *Game) separate(a, b *entity) {
	ab, bb := a.body(), b.body()
	if !ab.Overlaps(bb) {
		return
	}
	ox := math.Min(ab.MaxX, bb.MaxX) - math.Max(ab.MinX, bb.MinX)
	oy := math.Min(ab.MaxY, bb.MaxY) - math.Max(ab.MinY, bb.MinY)
	if ox <= 0 || oy <= 0 {
		return
	}
	if ox < oy { // empuja por el eje de menor solape
		push := ox / 2
		if a.x <= b.x {
			a.x, b.x = a.x-push, b.x+push
		} else {
			a.x, b.x = a.x+push, b.x-push
		}
	} else {
		push := oy / 2
		if a.y <= b.y {
			a.y, b.y = a.y-push, b.y+push
		} else {
			a.y, b.y = a.y+push, b.y-push
		}
	}
}

func drawBox(dst *ebiten.Image, b AABB, clr color.Color) {
	vector.StrokeRect(dst, float32(b.MinX), float32(b.MinY),
		float32(b.MaxX-b.MinX), float32(b.MaxY-b.MinY), 1, clr, false)
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0x14, 0x16, 0x1c, 0xff})
	// Franja caminable (verde tenue).
	vector.StrokeRect(screen, 0, float32(g.band.minY), screenWidth,
		float32(g.band.maxY-g.band.minY), 1, color.RGBA{0x30, 0x60, 0x30, 0xff}, false)
	// Pared (amarillo relleno).
	vector.DrawFilledRect(screen, float32(g.wall.MinX), float32(g.wall.MinY),
		float32(g.wall.MaxX-g.wall.MinX), float32(g.wall.MaxY-g.wall.MinY),
		color.RGBA{0x9a, 0x8a, 0x20, 0xff}, false)
	// Cuerpos (azul jugador, rojo enemigo).
	drawBox(screen, g.player.body(), color.RGBA{0x4a, 0xa3, 0xff, 0xff})
	drawBox(screen, g.enemy.body(), color.RGBA{0xff, 0x5a, 0x5a, 0xff})
	if g.debug {
		ebitenutil.DebugPrint(screen, fmt.Sprintf(
			"jugador pies (%.1f, %.1f)\nenemigo pies (%.1f, %.1f)",
			g.player.x, g.player.y, g.enemy.x, g.enemy.y))
	}
}

func (g *Game) Layout(w, h int) (int, int) { return screenWidth, screenHeight }

func main() {
	g := newGame()
	g.debug = true
	ebiten.SetWindowSize(screenWidth*2, screenHeight*2)
	ebiten.SetWindowTitle("Cap 04 — cajas que se tocan")
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
```

Léelo de arriba abajo: `Update` deja claro el **orden** (mover → limitar →
separar → volver a limitar), que es justo lo que advierte la sección 5. Juega con
él y rompe cosas a propósito: resuelve X e Y a la vez y verás cómo el jugador se
pega a la pared; quita el segundo `clamp` tras `separate` y verás cómo el empuje
saca a alguien de la franja. Cada «error frecuente» de la sección 9 lo puedes
reproducir aquí en diez segundos.

## 11. Ejercicio del capítulo

Parte del ejemplo de la sección 10 y amplíalo paso a paso:

1. Añade la coordenada `Z` y un salto con gravedad (sección 3). El cuerpo ya no
   colisiona mientras `Z` es grande; dibújalo subiendo en pantalla (`y - Z`) y deja
   la sombra en el suelo.
2. Separa `Hurtbox` del cuerpo y dibújala en otro color; hazla un poco más
   generosa y comprueba a ojo la diferencia.
3. Implementa `Hitbox.World` con `OffsetX` espejado por `Facing` y un ataque con la
   hitbox activa durante 2 ticks; dibújala en rojo solo en esos ticks.
4. Comprueba con el debug que un salto (`Z` alto) **no** golpea a un enemigo en el
   suelo: ahí se ve por qué hace falta la comprobación en `Z`.
5. Añade un segundo enemigo y confirma que la separación sigue siendo estable (sin
   temblores) con tres cuerpos.
6. Escribe tests, **sin abrir ventana**, de `Overlaps`, de la normalización de la
   diagonal y de `clamp`. Son funciones puras: el test es una tabla de casos.

Criterio de aceptación: puedes predecir si un golpe conecta mirando las cajas
dibujadas, y el jugador no atraviesa paredes ni se queda pegado.

## 12. Referencias

- `geom.go` para transformaciones (no para colisiones: usa tu propia matemática).
- `vector` para dibujar cajas de debug.
- `examples/platformer` para movimiento y gravedad básicos.
- `examples/isometric` si más adelante quieres cambiar la proyección.
