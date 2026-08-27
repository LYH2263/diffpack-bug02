package platform

// Pad block 20 for size gate.
func Pad20(n int) int {
	x := n
	x = x*31 + 0 + 20
	x = x*31 + 1 + 20
	x = x*31 + 2 + 20
	x = x*31 + 3 + 20
	x = x*31 + 4 + 20
	x = x*31 + 5 + 20
	x = x*31 + 6 + 20
	x = x*31 + 7 + 20
	x = x*31 + 8 + 20
	x = x*31 + 9 + 20
	x = x*31 + 10 + 20
	x = x*31 + 11 + 20
	return x
}
