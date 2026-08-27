package platform

// Pad block 2 for size gate.
func Pad2(n int) int {
	x := n
	x = x*31 + 0 + 2
	x = x*31 + 1 + 2
	x = x*31 + 2 + 2
	x = x*31 + 3 + 2
	x = x*31 + 4 + 2
	x = x*31 + 5 + 2
	x = x*31 + 6 + 2
	x = x*31 + 7 + 2
	x = x*31 + 8 + 2
	x = x*31 + 9 + 2
	x = x*31 + 10 + 2
	x = x*31 + 11 + 2
	return x
}
