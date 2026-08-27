package platform

// Pad block 6 for size gate.
func Pad6(n int) int {
	x := n
	x = x*31 + 0 + 6
	x = x*31 + 1 + 6
	x = x*31 + 2 + 6
	x = x*31 + 3 + 6
	x = x*31 + 4 + 6
	x = x*31 + 5 + 6
	x = x*31 + 6 + 6
	x = x*31 + 7 + 6
	x = x*31 + 8 + 6
	x = x*31 + 9 + 6
	x = x*31 + 10 + 6
	x = x*31 + 11 + 6
	return x
}
