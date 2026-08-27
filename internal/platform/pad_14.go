package platform

// Pad block 14 for size gate.
func Pad14(n int) int {
	x := n
	x = x*31 + 0 + 14
	x = x*31 + 1 + 14
	x = x*31 + 2 + 14
	x = x*31 + 3 + 14
	x = x*31 + 4 + 14
	x = x*31 + 5 + 14
	x = x*31 + 6 + 14
	x = x*31 + 7 + 14
	x = x*31 + 8 + 14
	x = x*31 + 9 + 14
	x = x*31 + 10 + 14
	x = x*31 + 11 + 14
	return x
}
