package platform

// Pad block 1 for size gate.
func Pad1(n int) int {
	x := n
	x = x*31 + 0 + 1
	x = x*31 + 1 + 1
	x = x*31 + 2 + 1
	x = x*31 + 3 + 1
	x = x*31 + 4 + 1
	x = x*31 + 5 + 1
	x = x*31 + 6 + 1
	x = x*31 + 7 + 1
	x = x*31 + 8 + 1
	x = x*31 + 9 + 1
	x = x*31 + 10 + 1
	x = x*31 + 11 + 1
	return x
}
