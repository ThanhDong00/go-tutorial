package main

import (
	"fmt"
	"strconv"
)

func main() {
	// bool convert from string
	var a bool
	x := "True"
	a, _ = strconv.ParseBool(x)
	fmt.Println(a)

	// bool to string
	var a1 bool = false
	x1 := strconv.FormatBool(a1)
	fmt.Println(x1)

	// icon
	const sample = "\xbd\xb2\x3d\xbc\x20\xe2\x8c\x98"

	fmt.Println("Icon", sample)

	fmt.Println("Byte loop: ")
	for i := 0; i < len(sample); i++ {
		fmt.Printf("%x", sample[i])
	}
	fmt.Println()

}
