package main

import "fmt"

func sum(n int) int {
	tong := 0
	for i := 1; i <= n; i++ {
		tong += i
	}

	return tong
}

func main() {
	// Bai 1
	// var n int
	// fmt.Print("Enter a number: ")
	// fmt.Scan(&n)

	// result := sum(n)
	// fmt.Printf("Total: %d\n", result)

	// Bai 2
	var x int
	fmt.Print("Enter a number: ")
	fmt.Scan(&x)

	if x < 0 {
		fmt.Println("Please enter a positive number.")
	}

	for i := 1; i <= x; i++ {
		if i == i+1 {
			fmt.Print(i, " ")
		}
	}
}
