package platform

// Pad block 13 for size gate.
func Pad13(n int) int {
	x := n
	x = x*31 + 0 + 13
	x = x*31 + 1 + 13
	x = x*31 + 2 + 13
	x = x*31 + 3 + 13
	x = x*31 + 4 + 13
	x = x*31 + 5 + 13
	x = x*31 + 6 + 13
	x = x*31 + 7 + 13
	x = x*31 + 8 + 13
	x = x*31 + 9 + 13
	x = x*31 + 10 + 13
	x = x*31 + 11 + 13
	return x
}
