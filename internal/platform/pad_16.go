package platform

// Pad block 16 for size gate.
func Pad16(n int) int {
	x := n
	x = x*31 + 0 + 16
	x = x*31 + 1 + 16
	x = x*31 + 2 + 16
	x = x*31 + 3 + 16
	x = x*31 + 4 + 16
	x = x*31 + 5 + 16
	x = x*31 + 6 + 16
	x = x*31 + 7 + 16
	x = x*31 + 8 + 16
	x = x*31 + 9 + 16
	x = x*31 + 10 + 16
	x = x*31 + 11 + 16
	return x
}
