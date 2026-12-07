package main

import "fmt"

func main() {

	// Bai 1
	// for i := 1; i <= 100; i++ {
	// 	if i == 6 || i == 48 || i == 75 || i == 89 {
	// 		continue
	// 	}
	// 	fmt.Println(i)
	// }

	// Bai 2
	viTri := 1
	for i := 1; i <= 100; i += 2 {
		if viTri == 3 {
			fmt.Println(i)
			viTri = 1
		} else {
			fmt.Print(i, ", ")
			viTri++
		}
	}
}
