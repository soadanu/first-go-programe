package main

func SplitWhiteSpaces(s string) []string {
	var out []string
	var current string

	for _, char := range s {
		if char == ' ' || char == '\n' || char == '\t' {
			if current != "" {
				out = append(out, current)
				current = ""
			}
		} else {
			current += string(char)
		}
	}

	if current != "" {
		out = append(out, current)
	}

	return out
}
