package main

import (
	"fmt"
)

// User struct for multiple return demonstration
type User struct {
	Name string
}

// Function
func add(a, b int) int {
	return a + b
}

// Multiple return
func getUser() (User, error) {
	return User{Name: "Rahul"}, nil
}

// Variadic
func sum(nums ...int) int {
	total := 0
	for _, num := range nums {
		total += num
	}
	return total
}

func main() {
	// Variable
	x := 10
	fmt.Println("Variable x:", x)

	// Constant
	const maxRetries = 3
	fmt.Println("Constant maxRetries:", maxRetries)

	// Loop
	fmt.Print("Loop: ")
	for i := 0; i < 10; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println()

	// If
	if x > 10 {
		fmt.Println("x is greater than 10")
	} else {
		fmt.Println("x is not greater than 10")
	}

	// Switch
	status := "ok"
	switch status {
	case "ok":
		fmt.Println("Switch status:", status)
	}

	// Array
	arr := [3]int{1, 2, 3}
	fmt.Println("Array:", arr)

	// Slice
	items := []int{1, 2, 3}
	fmt.Println("Slice:", items)

	// Append
	items = append(items, 4)
	fmt.Println("Append:", items)

	// Map
	users := map[int]string{
		1: "Rahul",
	}
	fmt.Println("Map users:", users)

	// Map lookup
	value, ok := users[1]
	fmt.Printf("Map lookup: value=%s, ok=%v\n", value, ok)

	// Range
	fmt.Print("Range: ")
	for _, item := range items {
		fmt.Print(item, " ")
	}
	fmt.Println()

	// Function call
	fmt.Println("add(3, 4):", add(3, 4))

	// Multiple return
	user, err := getUser()
	if err == nil {
		fmt.Println("getUser():", user.Name)
	}

	// Variadic call
	fmt.Println("sum(1, 2, 3, 4, 5):", sum(1, 2, 3, 4, 5))

	// Closure
	f := func() {
		fmt.Println("Closure executed")
	}
	f()

	// Pointer
	p := &x
	val := *p
	fmt.Println("Pointer address:", p, "value:", val)
}
