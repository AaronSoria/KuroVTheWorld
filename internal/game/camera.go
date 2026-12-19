package game

type Camera struct {
	X, Y float64 // esquina superior izquierda del mundo visible
}

func (c Camera) WorldToScreen(x, y, z float64) (float64, float64) {
	return x - c.X, y - z - c.Y
}
