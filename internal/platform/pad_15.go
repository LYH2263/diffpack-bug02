package platform

// Pad block 15 for size gate.
func Pad15(n int) int {
	x := n
	x = x*31 + 0 + 15
	x = x*31 + 1 + 15
	x = x*31 + 2 + 15
	x = x*31 + 3 + 15
	x = x*31 + 4 + 15
	x = x*31 + 5 + 15
	x = x*31 + 6 + 15
	x = x*31 + 7 + 15
	x = x*31 + 8 + 15
	x = x*31 + 9 + 15
	x = x*31 + 10 + 15
	x = x*31 + 11 + 15
	return x
}
