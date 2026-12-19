package game

import "math"

type World struct {
	Tick       int64
	Player     *Entity
	Entities   []*Entity
	MinX, MaxX float64
	MinY, MaxY float64
}

func NewWorld() *World {
	p := &Entity{ID: 1, Team: TeamPlayer, X: 120, Y: 200, W: 16, D: 14, Facing: 1, WalkSpeed: 2.5, Alive: true}
	e := &Entity{ID: 2, Team: TeamEnemy, X: 320, Y: 200, W: 16, D: 14, Facing: -1, WalkSpeed: 2.0, Alive: true}
	return &World{
		Player:   p,
		Entities: []*Entity{p, e},
		MinX:     8, MaxX: ScreenWidth - 8,
		MinY: 150, MaxY: 250,
	}
}

// Update avanza la simulación un tick. Es pura respecto a Ebitengine: solo
// depende de in, así que un test la llama directamente, sin abrir ventana.
func (w *World) Update(in InputState) {
	w.Tick++
	dx, dy := in.MoveX, in.MoveY
	if l := math.Hypot(dx, dy); l > 1 { // diagonal normalizada
		dx, dy = dx/l, dy/l
	}
	p := w.Player
	p.X += dx * p.WalkSpeed
	p.Y += dy * p.WalkSpeed
	if dx > 0 {
		p.Facing = 1
	} else if dx < 0 {
		p.Facing = -1
	}
	w.clamp(p)
}

func (w *World) clamp(e *Entity) {
	hw, hd := e.W/2, e.D/2
	e.X = math.Max(w.MinX+hw, math.Min(w.MaxX-hw, e.X))
	e.Y = math.Max(w.MinY+hd, math.Min(w.MaxY-hd, e.Y))
}

func (w *World) cleanup() {
	dst := w.Entities[:0]
	for _, e := range w.Entities {
		if e.Alive {
			dst = append(dst, e)
		}
	}
	// Limpia la cola para no retener punteros.
	for i := len(dst); i < len(w.Entities); i++ {
		w.Entities[i] = nil
	}
	w.Entities = dst
}

func (w *World) updatePlayer(in InputState) { /* intención y estados */ }
func (w *World) updateEnemies()             { /* IA */ }
func (w *World) integrateMovement()         { /* posición y colisiones */ }

// func (w *World) collectHits() []Hit         { /* hitboxes activas */ }
// func (w *World) applyHits(hits []Hit)       { /* daño y reacciones */ }
func (w *World) updateCamera() { /* seguimiento */ }
func (w *World) updateWaves()  { /* spawns y triggers */ }

func (w *World) ByID(id int) *Entity {
	for _, e := range w.Entities {
		if e.ID == id {
			return e
		}
	}
	return nil
}
