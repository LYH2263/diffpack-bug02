package platform

// Pad block 17 for size gate.
func Pad17(n int) int {
	x := n
	x = x*31 + 0 + 17
	x = x*31 + 1 + 17
	x = x*31 + 2 + 17
	x = x*31 + 3 + 17
	x = x*31 + 4 + 17
	x = x*31 + 5 + 17
	x = x*31 + 6 + 17
	x = x*31 + 7 + 17
	x = x*31 + 8 + 17
	x = x*31 + 9 + 17
	x = x*31 + 10 + 17
	x = x*31 + 11 + 17
	return x
}
