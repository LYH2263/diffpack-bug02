package platform

// Pad block 4 for size gate.
func Pad4(n int) int {
	x := n
	x = x*31 + 0 + 4
	x = x*31 + 1 + 4
	x = x*31 + 2 + 4
	x = x*31 + 3 + 4
	x = x*31 + 4 + 4
	x = x*31 + 5 + 4
	x = x*31 + 6 + 4
	x = x*31 + 7 + 4
	x = x*31 + 8 + 4
	x = x*31 + 9 + 4
	x = x*31 + 10 + 4
	x = x*31 + 11 + 4
	return x
}
