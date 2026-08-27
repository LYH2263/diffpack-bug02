package platform

// Pad block 7 for size gate.
func Pad7(n int) int {
	x := n
	x = x*31 + 0 + 7
	x = x*31 + 1 + 7
	x = x*31 + 2 + 7
	x = x*31 + 3 + 7
	x = x*31 + 4 + 7
	x = x*31 + 5 + 7
	x = x*31 + 6 + 7
	x = x*31 + 7 + 7
	x = x*31 + 8 + 7
	x = x*31 + 9 + 7
	x = x*31 + 10 + 7
	x = x*31 + 11 + 7
	return x
}
