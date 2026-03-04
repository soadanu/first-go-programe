package main

// Uppercase whole word
func UP(s string) string {
	r := []rune(s)
	for i := range r {
		if r[i] >= 'a' && r[i] <= 'z' {
			r[i] -= 32
		}
	}
	return string(r)
}

// Lowercase whole word
func LOW(s string) string {
	r := []rune(s)
	for i := range r {
		if r[i] >= 'A' && r[i] <= 'Z' {
			r[i] += 32
		}
	}
	return string(r)
}

// Capitalize first letter of each word
func CAP(s string) string {
	r := []rune(s)
	newWord := true

	for i := range r {
		if AlphaNumeric(r[i]) && newWord {
			if r[i] >= 'a' && r[i] <= 'z' {
				r[i] -= 32
			}
			newWord = false
		} else if r[i] >= 'A' && r[i] <= 'Z' {
			r[i] += 32
		} else if !AlphaNumeric(r[i]) {
			newWord = true
		}
	}
	return string(r)
}
