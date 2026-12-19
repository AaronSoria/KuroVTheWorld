package game

type Vec3 struct {
	X float64 // posición lateral, + derecha
	Y float64 // profundidad del suelo, + hacia la cámara
	Z float64 // altura sobre el suelo, + arriba
}

type Team int

const (
	TeamPlayer Team = iota
	TeamEnemy
)

type Kind int

const (
	KindPlayer Kind = iota
	KindThug
	KindBruiser
	KindBoss
)

type State int

const (
	StateIdle State = iota
	StateWalk
	StateJump
	StateAttack
	StateBlock
	StateHurt
	StateDown
	StateGetUp
	StateDead
)

type Entity struct {
	ID   int
	Kind Kind
	Team Team

	Pos    Vec3
	Vel    Vec3
	Facing int // +1 derecha, -1 izquierda

	// Caja del cuerpo en el plano del suelo (X/Y). Z se gestiona aparte.
	// Body Box

	State     State
	StateTick int // ticks desde que empezó el estado actual

	Health    int
	MaxHealth int

	WalkSpeedX float64 // px/tick
	WalkSpeedY float64

	// Anim Animator

	// Ataque actual (nil si no está atacando).
	// Move       *Move
	MoveTick   int
	MoveHit    bool
	HitTargets map[int]struct{} // IDs ya golpeados por este ataque

	Blocking    bool
	Blockstun   int
	Hitstop     int // ticks congelado por impacto
	Invuln      int // ticks de invulnerabilidad
	Hurt        int // ticks restantes de hitstun
	JuggleCount int

	ComboCount int
	ComboTimer int

	SolidWithAllies bool
	Alive           bool

	X         float64
	Y         float64
	W         float64
	D         float64
	WalkSpeed float64
}
