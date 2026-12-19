# 06 — Cámara, niveles y oleadas

Un beat 'em up se juega en un escenario que avanza a la derecha, se detiene en
ciertos puntos y se cierra hasta que el jugador limpia la zona. La cámara no es
solo seguimiento: marca el ritmo, oculta y revela enemigos y delimita el espacio
de combate.

> **De dónde venimos.** Hasta ahora el jugador-caja se movía en una sola pantalla.
> Aquí el mundo se hace **más ancho que la pantalla**: entra la cámara (que decide
> qué se ve) y las oleadas (que deciden cuándo aparece el peligro). Seguimos con el
> mismo prototipo en cajas —no hace falta un solo sprite para que el bucle de
> «avanzar → se cierra la zona → limpiar → seguir» se sienta bien—. El ejemplo de
> la sección 8 junta cámara, nivel largo, bloqueo y oleadas en un programa que
> recorres de principio a fin. Y ojo con una trampa del capítulo: la cámara y la
> sacudida se aplican **al dibujar**, nunca a la posición lógica; si las mezclas,
> las colisiones y el HUD se desincronizan.

## 1. Cámara

```go
type Camera struct {
	X, Y float64 // esquina superior izquierda del mundo visible
	W, H float64 // tamaño del viewport lógico

	MinX, MaxX float64
	MinY, MaxY float64

	Locked bool
	LockX  float64

	ShakeX, ShakeY  float64
	ShakeTicks      int
	ShakeStrength   float64
}
```

Proyección:

```go
func (c *Camera) WorldToScreen(x, y, z float64) (float64, float64) {
	return x - c.X, y - z - c.Y
}
```

### Seguimiento con zona muerta

Una cámara que sigue al jugador píxel a píxel marea. Usa una zona muerta: el
jugador puede moverse un poco sin que la cámara reaccione.

```go
func (c *Camera) Follow(target *Entity, smoothing float64) {
	if c.Locked {
		c.X += (c.LockX - c.X) * smoothing
		c.clamp()
		return
	}

	desired := target.Pos.X - c.W*0.5
	// Zona muerta horizontal.
	left := c.X + c.W*0.5 - 48
	right := c.X + c.W*0.5 + 48
	if target.Pos.X < left {
		desired = target.Pos.X - (c.W*0.5 - 48)
	} else if target.Pos.X > right {
		desired = target.Pos.X - (c.W*0.5 + 48)
	} else {
		desired = c.X
	}

	c.X += (desired - c.X) * smoothing
	c.clamp()
}
```

`clamp` limita a los bordes del nivel:

```go
func (c *Camera) clamp() {
	if c.MaxX-c.MinX <= c.W {
		c.X = (c.MinX + c.MaxX - c.W) / 2
	} else {
		c.X = math.Max(c.MinX, math.Min(c.MaxX-c.W, c.X))
	}
	// Igual para Y si el nivel tiene profundidad mayor que el viewport.
}
```

Para un beat 'em up de scroll horizontal, `Y` suele ser fija o con un rango
pequeño. Si la cámara sigue la profundidad, el escenario «respira» y puede
marear; valora si lo necesitas.

### Suavizado

```go
const cameraSmoothing = 0.12
```

Demasiado suave (0.02) y la cámara va con retraso; demasiado brusco (1.0) y se
pega al jugador. Ajusta con el movimiento real, no con el número.

### Bloqueo de cámara

Durante una oleada, la cámara se detiene y el jugador no puede salir de la zona:

```go
func (w *World) LockCameraAt(x float64) {
	w.Camera.Locked = true
	w.Camera.LockX = x
}
```

Además de bloquear la cámara, añade una pared invisible en el borde derecho (y
quizá izquierdo) para que el jugador no se salga del encuadre. La pared debe
desaparecer al limpiar la oleada.

### Sacudida

La sacudida se aplica **al dibujar**, no a la lógica:

```go
func (c *Camera) Shake(ticks int, strength float64) {
	c.ShakeTicks = max(c.ShakeTicks, ticks)
	c.ShakeStrength = max(c.ShakeStrength, strength)
}

func (c *Camera) UpdateShake() {
	if c.ShakeTicks <= 0 {
		c.ShakeX, c.ShakeY = 0, 0
		return
	}
	c.ShakeTicks--
	// Movimiento determinista y decreciente.
	t := float64(c.ShakeTicks)
	c.ShakeX = math.Sin(t*1.7) * c.ShakeStrength * (t / 10)
	c.ShakeY = math.Cos(t*2.3) * c.ShakeStrength * (t / 10)
}
```

Reglas:

- No sacudas en cada golpe; reserva la sacudida para impactos fuertes, jefes o
  explosiones.
- Ofrece una opción para reducir o desactivar la sacudida.
- No cambies `Camera.X` con la sacudida; si lo haces, las colisiones y el HUD
  quedan desincronizados.

## 2. Fondos y parallax

Capas típicas:

| Capa | Factor | Contenido |
|---|---|---|
| Cielo | 0 | Gradiente o color fijo |
| Lejos | 0.1–0.3 | Edificios, montañas |
| Medio | 0.4–0.7 | Vallas, carteles, árboles |
| Suelo | 1.0 | Acera, calzada, decorado jugable |
| Delante | 1.1–1.3 | Plantas, columnas que tapan parcialmente |

```go
type ParallaxLayer struct {
	Image  *ebiten.Image
	Factor float64
	Y      float64
}

func (l *ParallaxLayer) Draw(dst *ebiten.Image, cam Camera) {
	op := &ebiten.DrawImageOptions{}
	x := -cam.X * l.Factor
	// Repite horizontalmente si la imagen es más estrecha que el nivel.
	for x < float64(ScreenWidth) {
		op.GeoM.Reset()
		op.GeoM.Translate(math.Round(x), l.Y)
		dst.DrawImage(l.Image, op)
		x += float64(l.Image.Bounds().Dx())
	}
}
```

Detalles:

- Redondea la posición para evitar temblor.
- Si la capa se repite, asegúrate de que el borde izquierdo y derecho coinciden.
- El suelo se dibuja con factor 1.0 y debe cubrir toda la zona caminable.
- No dibujes capas fuera de la pantalla; el `for` anterior ya lo evita.
- Para fondos muy grandes, divide en tiles y dibuja solo los visibles.

## 3. Datos del nivel

Define el nivel como datos, no como código:

```go
type Level struct {
	Name         string
	Music        string
	Bounds       Bounds
	CameraBounds Bounds
	Waves        []Wave
	Props        []Prop
	ExitX        float64
}

type Wave struct {
	ID             string
	Trigger        Trigger
	LockCamera     bool
	CameraLockX    float64
	Spawns         []Spawn
	MaxAlive       int
	SpawnInterval  int // ticks entre spawns
	NextWhenClear  bool
}

type Trigger struct {
	PlayerX   float64
	AfterWave string
	Delay     int // ticks
}

type Spawn struct {
	Kind string
	X, Y float64
}

type Prop struct {
	Kind string
	X, Y float64
}
```

JSON de ejemplo:

```json
{
  "name": "street01",
  "music": "stage1",
  "bounds": { "minX": 0, "maxX": 3200, "minY": 180, "maxY": 300 },
  "cameraBounds": { "minX": 0, "maxX": 3200, "minY": 0, "maxY": 270 },
  "waves": [
    {
      "id": "w1",
      "trigger": { "playerX": 300 },
      "lockCamera": true,
      "cameraLockX": 240,
      "maxAlive": 2,
      "spawnInterval": 45,
      "nextWhenClear": true,
      "spawns": [
        { "kind": "thug", "x": 560, "y": 230 },
        { "kind": "thug", "x": 620, "y": 270 },
        { "kind": "bruiser", "x": 700, "y": 250 }
      ]
    },
    {
      "id": "w2",
      "trigger": { "playerX": 1200, "afterWave": "w1" },
      "lockCamera": true,
      "cameraLockX": 1140,
      "maxAlive": 3,
      "spawnInterval": 60,
      "nextWhenClear": true,
      "spawns": [
        { "kind": "thug", "x": 1450, "y": 220 },
        { "kind": "thug", "x": 1500, "y": 280 },
        { "kind": "bruiser", "x": 1600, "y": 250 }
      ]
    }
  ],
  "exitX": 3100
}
```

Ventajas:

- Cambiar el nivel no requiere recompilar.
- Puedes validar los datos al cargar (bounds, spawns dentro de la zona, oleadas
  con IDs únicos).
- Los tests pueden usar un nivel mínimo sin assets.

Carga y valida:

```go
func LoadLevel(path string) (*Level, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var l Level
	if err := json.Unmarshal(data, &l); err != nil {
		return nil, err
	}
	if err := l.Validate(); err != nil {
		return nil, err
	}
	return &l, nil
}
```

No dejes que un JSON mal escrito cree un enemigo en `(0,0)` o fuera del escenario;
falla al cargar, no en mitad de la partida.

## 4. Oleadas

### Máquina de estados

```go
type WaveState int

const (
	WaveWaiting WaveState = iota
	WaveSpawning
	WaveFighting
	WaveCleared
	WaveDone
)

type WaveRunner struct {
	Wave    *Wave
	State   WaveState
	Index   int // siguiente spawn
	Timer   int
	Alive   int
	Delay   int
}
```

Flujo:

```text
Waiting  --trigger--> Spawning
Spawning --spawn y espera--> Spawning / Fighting
Fighting --quedan enemigos--> Fighting
Fighting --Alive == 0 y todos spawned--> Cleared
Cleared  --siguiente trigger--> Waiting / Done
```

### Actualización

```go
func (r *WaveRunner) Update(w *World) {
	switch r.State {
	case WaveWaiting:
		if r.TriggerMet(w) {
			r.State = WaveSpawning
			r.Timer = 0
			if r.Wave.LockCamera {
				w.LockCameraAt(r.Wave.CameraLockX)
			}
		}

	case WaveSpawning:
		if r.Index >= len(r.Wave.Spawns) {
			r.State = WaveFighting
			return
		}
		if r.Alive >= r.Wave.MaxAlive {
			return
		}
		if r.Timer > 0 {
			r.Timer--
			return
		}
		w.Spawn(r.Wave.Spawns[r.Index])
		r.Index++
		r.Timer = r.Wave.SpawnInterval
		if r.Index >= len(r.Wave.Spawns) {
			r.State = WaveFighting
		}

	case WaveFighting:
		r.Alive = w.CountAlive(TeamEnemy)
		if r.Alive == 0 {
			r.State = WaveCleared
		}

	case WaveCleared:
		if r.Wave.LockCamera {
			w.UnlockCamera()
		}
		r.State = WaveDone
	}
}
```

`Alive` debe contar enemigos vivos, no solo spawneados. Un enemigo que está
muriendo pero aún se ve no debería bloquear la oleada para siempre; decide si
cuenta hasta que termina la animación o hasta que `Alive=false`. Lo habitual es
contar hasta que desaparece.

### Spawns justos

- **Fuera de la pantalla o en el borde**: no hagas aparecer un enemigo encima del
  jugador.
- **Profundidad válida**: `Y` dentro de `Bounds`, no en una pared.
- **Sin solapamiento**: comprueba que la caja no se solapa con otro cuerpo; si
  pasa, reintenta en otro punto o espera.
- **Máximo de vivos**: limita la presión simultánea.
- **Intervalo**: da tiempo a reaccionar entre apariciones.
- **Entrada desde el fondo o los lados**: coherente con el escenario. Un enemigo
  que sale de una puerta debe venir de esa puerta.

```go
func (w *World) Spawn(s Spawn) *Entity {
	e := w.Pool.Get()
	e.Kind = KindFromString(s.Kind)
	e.Team = TeamEnemy
	e.Pos = Vec3{X: s.X, Y: s.Y}
	e.Alive = true
	// ... vida, animación, IA
	w.Entities = append(w.Entities, e)
	return e
}
```

### Triggers

Un trigger puede ser:

- `PlayerX`: el jugador cruza una coordenada.
- `AfterWave`: la oleada anterior terminó.
- `Delay`: ticks desde que se cumple la condición.
- Combinación de los tres.

Evita triggers que dependan solo de un temporizador global: si el jugador se
entretiene, la siguiente oleada puede aparecer antes de tiempo. La condición
`AfterWave` + `PlayerX` es más robusta.

### Nivel terminado

Cuando la última oleada está limpia:

1. Desbloquea la cámara.
2. Abre la salida (quita la pared invisible).
3. Muestra una flecha o mensaje.
4. Al cruzar `ExitX`, transición a la siguiente escena o nivel.

No mezcles «oleada limpia» con «nivel terminado»: son dos estados distintos.

## 5. Pooling de entidades

Crear y destruir decenas de enemigos por nivel es manejable, pero un pool evita
asignaciones y bugs de referencias:

```go
type EntityPool struct {
	free []*Entity
}

func (p *EntityPool) Get() *Entity {
	if n := len(p.free); n > 0 {
		e := p.free[n-1]
		p.free = p.free[:n-1]
		return e
	}
	return &Entity{}
}

func (p *EntityPool) Put(e *Entity) {
	*e = Entity{} // limpia TODOS los campos
	p.free = append(p.free, e)
}
```

Peligro: si olvidas limpiar un campo (`HitTargets`, `Move`, `Anim.Current`,
`Hurt`, `Invuln`), el enemigo reutilizado hereda estado. Escribe un `Reset()`
explícito y testéalo. Si el juego es pequeño, no uses pool; la claridad vale más.

## 6. Debug de cámara y oleadas

Muestra en pantalla:

```text
cam: (x, y)  lock: sí/no
oleada: w2  estado: Fighting  vivos: 2/3  spawn: 1/3
jugador: (x, y)  bounds: [...]
```

Dibuja:

- El rectángulo visible de la cámara en el minimapa.
- Las coordenadas de trigger como líneas verticales.
- La zona caminable.
- Los puntos de spawn.
- El estado de cada enemigo.

Con eso, la mayoría de los bugs de «no aparece la oleada» se resuelven en
segundos.

## 7. Errores frecuentes

| Síntoma | Causa probable |
|---|---|
| La cámara se sale del nivel | Falta `clamp` a `CameraBounds` |
| El jugador sale del encuadre | Falta pared invisible al bloquear cámara |
| La oleada no termina | Se cuentan enemigos muertos o no spawneados |
| Aparecen enemigos encima del jugador | Spawn sin comprobar intersección |
| El fondo tiembla | Posición de parallax sin redondear |
| El nivel se ve borroso | Escala no entera o capas desalineadas |
| La sacudida descoloca el HUD | Se aplicó a la cámara lógica |
| Se puede saltar una oleada | Trigger sin pared o sin `AfterWave` |

## 8. Ejemplo completo: cámara y oleadas

Este programa recorre el bucle entero del capítulo: la cámara sigue al jugador con
zona muerta y se detiene en los bordes del nivel; al cruzar un trigger se **bloquea
la cámara** (con pared invisible), aparece una oleada por tandas respetando
`maxAlive`, y al limpiarla la cámara se libera y pasa la siguiente; tras la última,
se abre la salida. El «combate» está reducido a pulsar J cerca de un enemigo
—porque este capítulo trata de *cámara y oleadas*, no de golpes (ese es el
capítulo 05)—. Se ejecuta tal cual; muévete con A/D hasta el final del nivel.

Lo importante es la separación de responsabilidades: el `waveRunner` es **lógica
pura** que no conoce Ebitengine. Recibe un `waveCtx` con la posición del jugador,
cuántos enemigos viven y tres funciones (spawnear, bloquear y liberar cámara). Por
eso se puede testear sin ventana, como harás justo después.

```go
package main

import (
	"fmt"
	"image/color"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 480
	screenHeight = 270
	levelWidth   = 1600
	groundY      = 210.0
	playerW      = 16.0
	playerH      = 32.0
	walkSpeed    = 2.5
	attackRange  = 30.0
	exitX        = 1540.0
)

// ---- Cámara -----------------------------------------------------------------

type camera struct {
	x      float64 // esquina izquierda del mundo visible
	locked bool
	lockX  float64
}

func (c *camera) maxX() float64 { return levelWidth - screenWidth }

// follow sigue a targetX con zona muerta y suavizado, limitado a los bordes.
func (c *camera) follow(targetX, smoothing float64) {
	desired := c.x
	if c.locked {
		desired = c.lockX
	} else {
		const dead = 48.0
		center := c.x + screenWidth*0.5
		if targetX < center-dead {
			desired = c.x - (center - dead - targetX)
		} else if targetX > center+dead {
			desired = c.x + (targetX - (center + dead))
		}
	}
	c.x += (desired - c.x) * smoothing
	c.x = math.Max(0, math.Min(c.maxX(), c.x))
}

// ---- Oleadas (lógica pura, testeable sin ventana) ---------------------------

type spawnDef struct{ x, y float64 }

type wave struct {
	triggerX float64
	lockX    float64
	spawns   []spawnDef
	maxAlive int
	interval int // ticks entre apariciones
}

type waveState int

const (
	waveWaiting waveState = iota
	waveSpawning
	waveFighting
	waveCleared
	waveDone
)

type waveRunner struct {
	wave  *wave
	state waveState
	index int // siguiente spawn
	timer int
}

func newRunner(w *wave) *waveRunner { return &waveRunner{wave: w, state: waveWaiting} }

// waveCtx desacopla el runner del juego: en el test se pasan funciones falsas.
type waveCtx struct {
	playerX   float64
	alive     int
	spawn     func(spawnDef)
	lockCam   func(x float64)
	unlockCam func()
}

func (r *waveRunner) update(c waveCtx) {
	switch r.state {
	case waveWaiting:
		if c.playerX >= r.wave.triggerX {
			r.state = waveSpawning
			r.timer = 0
			c.lockCam(r.wave.lockX)
		}
	case waveSpawning:
		if r.index >= len(r.wave.spawns) {
			r.state = waveFighting
			return
		}
		if c.alive >= r.wave.maxAlive {
			return
		}
		if r.timer > 0 {
			r.timer--
			return
		}
		c.spawn(r.wave.spawns[r.index])
		r.index++
		r.timer = r.wave.interval
		if r.index >= len(r.wave.spawns) {
			r.state = waveFighting
		}
	case waveFighting:
		if c.alive == 0 {
			r.state = waveCleared
		}
	case waveCleared:
		c.unlockCam()
		r.state = waveDone
	}
}

// ---- Juego ------------------------------------------------------------------

type enemy struct {
	x, y  float64
	alive bool
}

type Game struct {
	px      float64
	pfacing int
	cam     camera
	enemies []*enemy
	waves   []*wave
	wi      int
	runner  *waveRunner
	exit    bool
	won     bool
}

func newGame() *Game {
	g := &Game{
		px:      40,
		pfacing: 1,
		waves: []*wave{
			{triggerX: 260, lockX: 200, maxAlive: 2, interval: 40, spawns: []spawnDef{
				{560, groundY}, {620, groundY}, {680, groundY}}},
			{triggerX: 900, lockX: 840, maxAlive: 2, interval: 40, spawns: []spawnDef{
				{1150, groundY}, {1210, groundY}}},
		},
	}
	g.runner = newRunner(g.waves[0])
	return g
}

func (g *Game) countAlive() int {
	n := 0
	for _, e := range g.enemies {
		if e.alive {
			n++
		}
	}
	return n
}

func (g *Game) Update() error {
	if !ebiten.IsFocused() {
		return nil
	}
	// Movimiento.
	if ebiten.IsKeyPressed(ebiten.KeyA) || ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
		g.px, g.pfacing = g.px-walkSpeed, -1
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) || ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
		g.px, g.pfacing = g.px+walkSpeed, 1
	}
	g.px = math.Max(playerW/2, math.Min(levelWidth-playerW/2, g.px))
	// Pared invisible mientras la cámara está bloqueada.
	if g.cam.locked {
		g.px = math.Max(g.cam.x+playerW/2, math.Min(g.cam.x+screenWidth-playerW/2, g.px))
	}

	// "Combate" simplificado: J derrota al enemigo vivo más cercano en rango.
	if inpututil.IsKeyJustPressed(ebiten.KeyJ) {
		for _, e := range g.enemies {
			if e.alive && math.Abs(e.x-g.px) <= attackRange {
				e.alive = false
				break
			}
		}
	}

	// Cámara.
	g.cam.follow(g.px, 0.12)

	// Oleada actual.
	if g.runner != nil {
		g.runner.update(waveCtx{
			playerX:   g.px,
			alive:     g.countAlive(),
			spawn:     func(s spawnDef) { g.enemies = append(g.enemies, &enemy{x: s.x, y: s.y, alive: true}) },
			lockCam:   func(x float64) { g.cam.locked, g.cam.lockX = true, x },
			unlockCam: func() { g.cam.locked = false },
		})
		if g.runner.state == waveDone {
			g.wi++
			if g.wi < len(g.waves) {
				g.runner = newRunner(g.waves[g.wi])
			} else {
				g.runner = nil
				g.exit = true
			}
		}
	}

	if g.exit && g.px >= exitX {
		g.won = true
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0x12, 0x14, 0x1a, 0xff})
	sx := func(worldX float64) float32 { return float32(math.Round(worldX - g.cam.x)) }

	// Suelo.
	vector.StrokeLine(screen, 0, groundY, screenWidth, groundY, 1,
		color.RGBA{0x3a, 0x3a, 0x44, 0xff}, false)

	// Salida (verde cuando está abierta).
	exitClr := color.RGBA{0x55, 0x55, 0x33, 0xff}
	if g.exit {
		exitClr = color.RGBA{0x40, 0xff, 0x60, 0xff}
	}
	vector.StrokeLine(screen, sx(exitX), 40, sx(exitX), groundY, 2, exitClr, false)

	// Enemigos vivos (rojo).
	for _, e := range g.enemies {
		if !e.alive {
			continue
		}
		vector.DrawFilledRect(screen, sx(e.x)-playerW/2, float32(e.y-playerH),
			playerW, playerH, color.RGBA{0xff, 0x5a, 0x5a, 0xff}, false)
	}

	// Jugador (azul).
	vector.DrawFilledRect(screen, sx(g.px)-playerW/2, float32(groundY-playerH),
		playerW, playerH, color.RGBA{0x4a, 0xa3, 0xff, 0xff}, false)

	st := "-"
	if g.runner != nil {
		st = []string{"Waiting", "Spawning", "Fighting", "Cleared", "Done"}[g.runner.state]
	}
	msg := fmt.Sprintf("A/D mover  J golpear\ncam x=%.0f lock=%v\noleada %d/%d estado=%s vivos=%d\njugador x=%.0f",
		g.cam.x, g.cam.locked, g.wi+1, len(g.waves), st, g.countAlive(), g.px)
	if g.won {
		msg += "\n\n¡NIVEL LIMPIO!"
	} else if g.exit {
		msg += "\n\nsalida abierta ->"
	}
	ebitenutil.DebugPrint(screen, msg)
}

func (g *Game) Layout(w, h int) (int, int) { return screenWidth, screenHeight }

func main() {
	ebiten.SetWindowSize(screenWidth*2, screenHeight*2)
	ebiten.SetWindowTitle("Cap 06 — cámara y oleadas")
	if err := ebiten.RunGame(newGame()); err != nil {
		log.Fatal(err)
	}
}
```

Rompe cosas a propósito: quita el `clamp` final de `follow` y la cámara se saldrá
del nivel; borra la línea de la pared invisible y podrás caminar fuera del encuadre
durante la oleada; cuenta enemigos «spawneados» en vez de «vivos» y la oleada no
terminará nunca. Son exactamente los errores de la sección 7, reproducibles aquí.

### El test de las oleadas (sin ventana)

Como `waveRunner.update` solo depende de su `waveCtx`, se prueba con un contexto
falso que cuenta spawns y registra el bloqueo de cámara. Guárdalo como
`wave_test.go` y ejecútalo con `go test`:

```go
package main

import "testing"

// Recorre un WaveRunner entero sin abrir ventana, usando un contexto falso.
func TestWaveRunnerTransiciones(t *testing.T) {
	w := &wave{
		triggerX: 100,
		lockX:    80,
		maxAlive: 2,
		interval: 0, // sin espera entre spawns para simplificar el test
		spawns:   []spawnDef{{200, 0}, {260, 0}},
	}
	r := newRunner(w)

	alive := 0
	locked := false
	ctx := func(playerX float64) waveCtx {
		return waveCtx{
			playerX:   playerX,
			alive:     alive,
			spawn:     func(spawnDef) { alive++ },
			lockCam:   func(float64) { locked = true },
			unlockCam: func() { locked = false },
		}
	}

	// 1. El jugador aún no llega al trigger: sigue esperando.
	r.update(ctx(50))
	if r.state != waveWaiting {
		t.Fatalf("antes del trigger estado=%v; quiero waveWaiting", r.state)
	}

	// 2. Cruza el trigger: pasa a Spawning y bloquea la cámara.
	r.update(ctx(120))
	if r.state != waveSpawning || !locked {
		t.Fatalf("tras el trigger estado=%v locked=%v; quiero waveSpawning y locked", r.state, locked)
	}

	// 3. Spawnea los dos enemigos (interval=0) y pasa a Fighting.
	r.update(ctx(120)) // spawn #1
	r.update(ctx(120)) // spawn #2 -> Fighting
	if r.state != waveFighting {
		t.Fatalf("tras spawnear estado=%v; quiero waveFighting", r.state)
	}
	if alive != 2 {
		t.Fatalf("spawneó %d enemigos; quiero 2", alive)
	}

	// 4. Con enemigos vivos sigue en Fighting.
	r.update(ctx(120))
	if r.state != waveFighting {
		t.Fatalf("con enemigos vivos estado=%v; quiero waveFighting", r.state)
	}

	// 5. El jugador los derrota: Fighting -> Cleared.
	alive = 0
	r.update(ctx(120))
	if r.state != waveCleared {
		t.Fatalf("sin enemigos estado=%v; quiero waveCleared", r.state)
	}

	// 6. Cleared -> Done y desbloquea la cámara.
	r.update(ctx(120))
	if r.state != waveDone || locked {
		t.Fatalf("al terminar estado=%v locked=%v; quiero waveDone y cámara libre", r.state, locked)
	}
}

// maxAlive frena los spawns hasta que hay hueco.
func TestWaveRunnerMaxAlive(t *testing.T) {
	w := &wave{
		triggerX: 0,
		maxAlive: 1,
		interval: 0,
		spawns:   []spawnDef{{0, 0}, {0, 0}},
	}
	r := newRunner(w)
	alive := 0
	mk := func() waveCtx {
		return waveCtx{alive: alive, spawn: func(spawnDef) { alive++ },
			lockCam: func(float64) {}, unlockCam: func() {}}
	}

	r.update(mk()) // Waiting -> Spawning (trigger 0)
	r.update(mk()) // spawn #1 (alive=1)
	r.update(mk()) // alive>=maxAlive: NO spawnea
	if alive != 1 {
		t.Fatalf("con maxAlive=1 spawneó %d; quiero 1", alive)
	}
	alive = 0      // el jugador mata al primero
	r.update(mk()) // ahora hay hueco: spawn #2 -> Fighting
	if alive != 1 || r.state != waveFighting {
		t.Fatalf("tras liberar hueco alive=%d estado=%v; quiero 1 y waveFighting", alive, r.state)
	}
}
```

## 9. Ejercicio del capítulo

Parte del ejemplo de la sección 8 y amplíalo hacia el nivel «de verdad»:

1. Mueve las oleadas del código a un **JSON** (`Level`, `Wave`, `Spawn`) y cárgalo
   con `LoadLevel` + `Validate`. El ejemplo ya tiene la forma de los datos; solo
   hay que externalizarlos.
2. Añade `parallax` con tres capas (sección 2) y confirma que no tiemblan al
   redondear.
3. Dibuja en modo debug las líneas de `triggerX` y la franja caminable sobre el
   mundo, con la cámara aplicada.
4. Haz que un spawn no aparezca encima del jugador: si el punto está en pantalla y
   cerca, reintenta o espera.
5. Añade un segundo `trigger` por `AfterWave` además de `PlayerX` (sección 4) y
   comprueba que no se puede saltar una oleada.
6. Añade `Shake` a la cámara **solo al dibujar** y dispárala al limpiar una oleada;
   verifica que el HUD no se mueve.
7. Amplía `wave_test.go`: una oleada con `interval > 0` espera los ticks correctos
   entre spawns; un trigger `AfterWave` no se cumple antes de tiempo.

Criterio de aceptación: puedes recorrer el nivel, provocar las oleadas, ver que la
cámara se bloquea y se libera, y terminar el nivel sin tocar el código; y el test
del `WaveRunner` pasa sin abrir ventana.

## 10. Referencias

- `examples/camera` para una cámara con transformación.
- `examples/infinitescroll` para fondos repetidos.
- `examples/platformer` para scroll y gravedad.
- `encoding/json` y `//go:embed` para niveles.
- `image.Rectangle` para bounds y validación.
