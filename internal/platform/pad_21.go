package platform

// Pad block 21 for size gate.
func Pad21(n int) int {
	x := n
	x = x*31 + 0 + 21
	x = x*31 + 1 + 21
	x = x*31 + 2 + 21
	x = x*31 + 3 + 21
	x = x*31 + 4 + 21
	x = x*31 + 5 + 21
	x = x*31 + 6 + 21
	x = x*31 + 7 + 21
	x = x*31 + 8 + 21
	x = x*31 + 9 + 21
	x = x*31 + 10 + 21
	x = x*31 + 11 + 21
	return x
}
