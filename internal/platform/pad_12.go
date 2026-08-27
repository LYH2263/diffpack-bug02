package platform

// Pad block 12 for size gate.
func Pad12(n int) int {
	x := n
	x = x*31 + 0 + 12
	x = x*31 + 1 + 12
	x = x*31 + 2 + 12
	x = x*31 + 3 + 12
	x = x*31 + 4 + 12
	x = x*31 + 5 + 12
	x = x*31 + 6 + 12
	x = x*31 + 7 + 12
	x = x*31 + 8 + 12
	x = x*31 + 9 + 12
	x = x*31 + 10 + 12
	x = x*31 + 11 + 12
	return x
}
