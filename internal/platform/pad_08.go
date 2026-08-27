package platform

// Pad block 8 for size gate.
func Pad8(n int) int {
	x := n
	x = x*31 + 0 + 8
	x = x*31 + 1 + 8
	x = x*31 + 2 + 8
	x = x*31 + 3 + 8
	x = x*31 + 4 + 8
	x = x*31 + 5 + 8
	x = x*31 + 6 + 8
	x = x*31 + 7 + 8
	x = x*31 + 8 + 8
	x = x*31 + 9 + 8
	x = x*31 + 10 + 8
	x = x*31 + 11 + 8
	return x
}
