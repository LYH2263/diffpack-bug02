package platform

// Pad block 9 for size gate.
func Pad9(n int) int {
	x := n
	x = x*31 + 0 + 9
	x = x*31 + 1 + 9
	x = x*31 + 2 + 9
	x = x*31 + 3 + 9
	x = x*31 + 4 + 9
	x = x*31 + 5 + 9
	x = x*31 + 6 + 9
	x = x*31 + 7 + 9
	x = x*31 + 8 + 9
	x = x*31 + 9 + 9
	x = x*31 + 10 + 9
	x = x*31 + 11 + 9
	return x
}
