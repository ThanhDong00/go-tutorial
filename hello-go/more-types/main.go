package main

import "fmt"

type Vertex struct {
	X int
	Y int
}

func main() {
	// Pointer: *p => value; &x => address of x in memory.
	i, j := 42, 2701

	p := &i         // point p to i
	fmt.Println(*p) // read i through the pointer p
	*p = 21         // set i through the pointer p
	fmt.Println(i)

	p = &j
	*p = *p / 37 // divide j through the pointer
	fmt.Println(j)

	// ---------------------------------------------------------------------------

	// Struct: is a collection of fields
	v := Vertex{1, 2}
	v.X = 4
	fmt.Println(v)

	// Struct: struct fields can accessed through a struct pointer
	// Syntax: (*p).X but that notation is cumbersome, so the language permits us to write just `p.x`
	p1 := &v
	p1.X = 1e9 // instead (*p1).X = 1e9
	fmt.Println(v)

	// Struct literals:
	var (
		v1 = Vertex{1, 2}
		v2 = Vertex{X: 1}  // Y:0 is implicit
		v3 = Vertex{}      // X:0, Y:0
		p2 = &Vertex{1, 2} // has type *Vertex
	)
	fmt.Println(v1, v2, v3, p2)

	// ---------------------------------------------------------------------------

	// Array: cannot be resized
	var a [2]string
	a[0] = "Hello"
	a[1] = "World"
	fmt.Println(a[0], a[1])
	fmt.Println(a)

	primes := [6]int{2, 3, 5, 7, 11, 13}
	fmt.Println(primes)

	// ---------------------------------------------------------------------------

	// Slices: literal is like an array without the length
	// Slices: []T is a slice with elements of type T. Can using a[low: high] to create a slice from array
	var s = primes[1:4]
	fmt.Println(s)

	// Slices: are like references to arrays => changing the elements on slice modifies the corresponding elements of it underlying array. Other slices that share the same underlying array will see those changes.
	names := [4]string{
		"John",
		"Paul",
		"George",
		"Ringo",
	}
	fmt.Println(names)

	name1 := names[:2]
	name2 := names[1:3]
	fmt.Println(name1, name2)

	name2[0] = "XXX"
	fmt.Println(name1, name2)
	fmt.Println(names)

	// Slices:
	s1 := []struct {
		x int
		b bool
	}{
		{2, true},
		{3, false},
	}
	fmt.Println(s1)

	// Slices: have length and capacity
	// 		The length is a number of elements it contains
	// 		The capacity is the number of elements of the underlying array, counting from the first element in the slice.
	// Slices: can be created with `make` function; this is how you create a dynamically-sized arrays => make([]type, length, capacity)
	a1 := make([]int, 5)
	printSlice("a1", a1)

	b1 := make([]int, 0, 5)
	printSlice("b1", b1)

	c1 := b1[:2]
	printSlice("c1", c1)

	d1 := c1[2:5]
	printSlice("d1", d1)

	// Slices: append
	var s2 []int
	printSlice("\ns2", s2)

	s2 = append(s2, 0)
	printSlice("s2", s2)

	// The slice grows as needed.
	s2 = append(s2, 1)
	printSlice("s2", s2)

	// We can add more than one element at a time.
	s2 = append(s2, 2, 3, 4)
	printSlice("s2", s2)

	// ---------------------------------------------------------------------------

	// Range: is a form of the `for` loop over a slice or map
	// Range: with a slice will return two value: first is the index, second is the copy of the element at that index.
	var pow = []int{1, 2, 4, 8, 16, 32, 64, 128}

	for i, v := range pow {
		fmt.Printf("2**%d = %d\n", i, v)
	}

	// Range: you can skip index or value by using _
	pow2 := make([]int, 10)
	for i := range pow2 {
		pow2[i] = 1 << uint(i) // == 2**i
	}
	for _, value := range pow2 {
		fmt.Printf("%d\n", value)
	}

	// ---------------------------------------------------------------------------

	// Map: map[KeyType]ValueType
	// Map: A nil map has no keys, nor can keys be added
	var m map[string]Vertex     // A nil map => only read => cannot add key
	m = make(map[string]Vertex) // Initial map => can read and write
	m["Bell Labs"] = Vertex{40, -74}
	fmt.Println("Bell Labs", m["Bell Labs"])

	// Map: literals are like struct literals, but key is required
	var m2 = map[string]Vertex{
		"Google": Vertex{
			37, -122,
		},
		"Bell Labs": {
			40, -74,
		},
	}
	fmt.Println(m2)

	// Map: Mutating
	m3 := make(map[string]int)

	m3["Answer"] = 42
	fmt.Println("The value:", m3["Answer"])

	m3["Answer"] = 48
	fmt.Println("The value:", m3["Answer"])

	delete(m3, "Answer")
	fmt.Println("The value:", m3["Answer"])

	mapValue, ok := m3["Answer"]
	fmt.Println("The value:", mapValue, "Present?", ok)
}

func printSlice(s string, x []int) {
	fmt.Printf("%s len=%d cap=%d %v\n",
		s, len(x), cap(x), x)
}
