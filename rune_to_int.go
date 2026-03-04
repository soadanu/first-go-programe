package main

func RuneToInt(c rune) int {
	if c >= '0' && c <= '9' {
		return int(c - '0')
	}
	return 0
}
