package main

import "fmt"

func main() {
	var i, j int = 1, 2
	k := 3
	c, python, java := true, false, "no!"

	fmt.Println(i, j, k, c, python, java)

	// Arrays
	var arr1 [3]int

	for i := range 3 {
		arr1[i] = i
	}

	fmt.Println(arr1)

	// Using range
	for index, value := range arr1 {
		fmt.Println(value)
		_ = index
	}

	arr2 := [2]string{"Hello", "world"}
	fmt.Println(arr2)
}
