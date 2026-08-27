package platform

// Pad block 11 for size gate.
func Pad11(n int) int {
	x := n
	x = x*31 + 0 + 11
	x = x*31 + 1 + 11
	x = x*31 + 2 + 11
	x = x*31 + 3 + 11
	x = x*31 + 4 + 11
	x = x*31 + 5 + 11
	x = x*31 + 6 + 11
	x = x*31 + 7 + 11
	x = x*31 + 8 + 11
	x = x*31 + 9 + 11
	x = x*31 + 10 + 11
	x = x*31 + 11 + 11
	return x
}
