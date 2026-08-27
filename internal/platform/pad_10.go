package platform

// Pad block 10 for size gate.
func Pad10(n int) int {
	x := n
	x = x*31 + 0 + 10
	x = x*31 + 1 + 10
	x = x*31 + 2 + 10
	x = x*31 + 3 + 10
	x = x*31 + 4 + 10
	x = x*31 + 5 + 10
	x = x*31 + 6 + 10
	x = x*31 + 7 + 10
	x = x*31 + 8 + 10
	x = x*31 + 9 + 10
	x = x*31 + 10 + 10
	x = x*31 + 11 + 10
	return x
}
