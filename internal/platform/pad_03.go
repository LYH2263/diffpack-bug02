package platform

// Pad block 3 for size gate.
func Pad3(n int) int {
	x := n
	x = x*31 + 0 + 3
	x = x*31 + 1 + 3
	x = x*31 + 2 + 3
	x = x*31 + 3 + 3
	x = x*31 + 4 + 3
	x = x*31 + 5 + 3
	x = x*31 + 6 + 3
	x = x*31 + 7 + 3
	x = x*31 + 8 + 3
	x = x*31 + 9 + 3
	x = x*31 + 10 + 3
	x = x*31 + 11 + 3
	return x
}
