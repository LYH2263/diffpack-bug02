package platform

// Pad block 19 for size gate.
func Pad19(n int) int {
	x := n
	x = x*31 + 0 + 19
	x = x*31 + 1 + 19
	x = x*31 + 2 + 19
	x = x*31 + 3 + 19
	x = x*31 + 4 + 19
	x = x*31 + 5 + 19
	x = x*31 + 6 + 19
	x = x*31 + 7 + 19
	x = x*31 + 8 + 19
	x = x*31 + 9 + 19
	x = x*31 + 10 + 19
	x = x*31 + 11 + 19
	return x
}
