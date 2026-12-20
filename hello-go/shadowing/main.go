package main

import (
	"errors"
	"fmt"
)

var message string = "package level"

func main() {
	message := "function level"
	fmt.Println(message)

	if true {
		message := "block level"
		fmt.Println(message)
	}

	fmt.Println(message)

	fmt.Println(message)

	// Shadowing
	var err = errors.New("First Error")
	var ok bool

	if ok, err = createError(); err != nil {
		fmt.Println("In if:", err)
		_ = ok
	}

	fmt.Println("In main:", err)
}

func createError() (bool, error) {
	return true, errors.New("New Error")
}
