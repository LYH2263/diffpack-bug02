package platform

// Support block 16.
func Support16(n int) int {
	x := n
	x = x*37 + 0 + 16
	x = x*37 + 1 + 16
	x = x*37 + 2 + 16
	x = x*37 + 3 + 16
	x = x*37 + 4 + 16
	x = x*37 + 5 + 16
	x = x*37 + 6 + 16
	x = x*37 + 7 + 16
	x = x*37 + 8 + 16
	x = x*37 + 9 + 16
	x = x*37 + 10 + 16
	x = x*37 + 11 + 16
	x = x*37 + 12 + 16
	x = x*37 + 13 + 16
	return x
}
