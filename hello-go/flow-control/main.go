package main

import (
	"fmt"
	"math"
	"runtime"
	"time"
)

func main() {

	// Go has only one loop construct: FOR
	// for init statement; condition expression; post statement {...}
	sum := 0
	for i := 0; i < 10; i++ {
		sum += i
	}
	fmt.Println("Sum: ", sum)

	// The init and post statements are optional => FOR turn into WHILE loop
	for sum < 1000 {
		sum += sum
	}
	fmt.Println(sum)

	// If you omit the condition it will loop forever
	// Example: for {}

	fmt.Println(sqrt(2), sqrt(-4))
	fmt.Println(
		pow(3, 2, 10),
		pow(3, 3, 20),
	)

	// Switch
	// break statement is provided automatically
	switch os := runtime.GOOS; os {
	case "darwin":
		fmt.Println("macOS.")
	case "linux":
		fmt.Println("linux.")
	default:
		fmt.Printf("%s.\n", os)
	}

	// Switch with no condition is the same as switch true
	t := time.Now()
	switch {
	case t.Hour() < 12:
		fmt.Println("Morning")
	case t.Hour() < 17:
		fmt.Println("Afternoon")
	default:
		fmt.Println("Evening")
	}

	// Defer statement defers the execution of a function until the surrounding function returns
	// The deferred call's arguments are evaluated immediately, but the function call not executed until the surrounding function returns
	defer fmt.Println("world")
	fmt.Println("hello")

	// Deferred function calls are pushed onto a stack, and then executed in last-in-first-out order.
	fmt.Println("counting")

	for i := 0; i < 10; i++ {
		defer fmt.Println(i)
	}

	fmt.Println("done")
}

func sqrt(x float64) string {
	if x < 0 {
		return sqrt(-x) + "i"
	}

	return fmt.Sprint(math.Sqrt(x))
}

func pow(x, n, lim float64) float64 {

	// Like for, if statement can start with a short statement to execute befor the condition
	// Variables declared inside an if short statement are also available inside any of the else blocks
	if v := math.Pow(x, n); v < lim {
		return v
	} else {
		fmt.Printf("%g >= %g\n", v, lim)
	}

	return lim
}
