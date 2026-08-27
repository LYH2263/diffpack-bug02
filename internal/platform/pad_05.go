package platform

// Pad block 5 for size gate.
func Pad5(n int) int {
	x := n
	x = x*31 + 0 + 5
	x = x*31 + 1 + 5
	x = x*31 + 2 + 5
	x = x*31 + 3 + 5
	x = x*31 + 4 + 5
	x = x*31 + 5 + 5
	x = x*31 + 6 + 5
	x = x*31 + 7 + 5
	x = x*31 + 8 + 5
	x = x*31 + 9 + 5
	x = x*31 + 10 + 5
	x = x*31 + 11 + 5
	return x
}
