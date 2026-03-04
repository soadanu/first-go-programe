package main

import "fmt"

func Params(nbr int) bool {
	if nbr == 2 {
		return true
	} else if nbr > 2 {
		fmt.Println("Too many arguments")
	} else {
		fmt.Println("File name missing")
	}
	return false
}
