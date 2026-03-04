package main

func Voyelle(c rune) bool {
	return c == 'a' || c == 'e' || c == 'i' ||
		c == 'o' || c == 'u' || c == 'y' || c == 'h' ||
		c == 'A' || c == 'E' || c == 'I' ||
		c == 'O' || c == 'U' || c == 'Y' || c == 'H'
}
