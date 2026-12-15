package game

// pos identifies a map cell.
type pos struct {
	x, y int
}

// abs returns the absolute value of n.
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
