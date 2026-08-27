package platform

// Pad block 18 for size gate.
func Pad18(n int) int {
	x := n
	x = x*31 + 0 + 18
	x = x*31 + 1 + 18
	x = x*31 + 2 + 18
	x = x*31 + 3 + 18
	x = x*31 + 4 + 18
	x = x*31 + 5 + 18
	x = x*31 + 6 + 18
	x = x*31 + 7 + 18
	x = x*31 + 8 + 18
	x = x*31 + 9 + 18
	x = x*31 + 10 + 18
	x = x*31 + 11 + 18
	return x
}
