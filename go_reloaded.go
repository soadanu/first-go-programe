package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {

	// ARGUMENT CHECK (MANDATORY)
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . <inputfile> <outputfile>")
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	var sentence string
	var sentence2 string
	var sentence3 []string
	var sentence4 []string
	var sentence5 string
	var low string
	var i int

	// READ INPUT FILE
	content, err := os.ReadFile(inputFile)
	if err != nil {
		panic(err)
	}

	// CREATE / TRUNCATE OUTPUT FILE
	file2, err := os.OpenFile(outputFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		panic(err)
	}
	defer file2.Close()

	sentence2 = string(content)
	sentence3 = SplitWhiteSpaces(sentence2)

	// ===== HANDLE COMMANDS =====
	for a := range sentence3 {
		if a == 0 {
			continue
		}

		switch sentence3[a] {

		case "(cap)":
			sentence3[a] = ""
			sentence3[a-1] = CAP(sentence3[a-1])

		case "(low)":
			sentence3[a] = ""
			sentence3[a-1] = LOW(sentence3[a-1])

		case "(up)":
			sentence3[a] = ""
			sentence3[a-1] = UP(sentence3[a-1])

		case "(bin)":
			output, err := strconv.ParseInt(sentence3[a-1], 2, 64)
			if err != nil {
				panic(err)
			}
			sentence3[a] = ""
			sentence3[a-1] = strconv.Itoa(int(output))

		case "(hex)":
			output, err := strconv.ParseInt(sentence3[a-1], 16, 64)
			if err != nil {
				panic(err)
			}
			sentence3[a] = ""
			sentence3[a-1] = strconv.Itoa(int(output))

		case "(cap,", "(up,", "(low,", "(hex,", "(bin,":
			low = sentence3[a+1]
			sentence3[a] = ""

			for _, c := range low {
				if c >= '0' && c <= '9' {
					i = RuneToInt(c)
				}
			}

			for i > 0 {
				switch sentence3[a] {
				case "(cap,":
					sentence3[a-i] = CAP(sentence3[a-i])
				case "(up,":
					sentence3[a-i] = UP(sentence3[a-i])
				case "(low,":
					sentence3[a-i] = LOW(sentence3[a-i])
				case "(hex,":
					val, _ := strconv.ParseInt(sentence3[a-i], 16, 64)
					sentence3[a-i] = strconv.Itoa(int(val))
				case "(bin,":
					val, _ := strconv.ParseInt(sentence3[a-i], 2, 64)
					sentence3[a-i] = strconv.Itoa(int(val))
				}
				i--
			}

			sentence3[a] = ""
			sentence3[a+1] = ""
		}
	}

	// ===== PUNCTUATION SPACING =====
	for p, cha := range sentence3 {
		var savecha string
		for _, r := range cha {
			if Punctuation(string(r)) {
				savecha += string(r) + " "
			} else {
				savecha += string(r)
			}
		}
		sentence3[p] = savecha
	}

	for _, cha := range sentence3 {
		if cha != " " && cha != "" {
			sentence4 = append(sentence4, cha)
		}
	}

	for _, f := range sentence4 {
		sentence5 += f + " "
	}

	// ===== FINAL PASS =====
	sentence6 := SplitWhiteSpaces(sentence5)

	for g, ch := range sentence6 {
		Punc := 0

		if g+1 < len(sentence6) {
			next := sentence6[g+1]
			for h := range next {
				if h+1 < len(next) && Punctuation(string(next[h])) && Punctuation(string(next[h+1])) {
					Punc = 1
				}
			}
		}

		// a → an
		if ch == "a" && g+1 < len(sentence6) && Voyelle(rune(sentence6[g+1][0])) {
			ch = "an"
		}

		if g+1 < len(sentence6) && !Punctuation(sentence6[g+1]) && Punc != 1 && !apostrophe(sentence6[g]) {
			sentence += ch + " "
		} else {
			sentence += ch
		}
	}

	//  WRITE RESULT
	_, err = file2.WriteString(sentence)
	if err != nil {
		panic(err)
	}
}
