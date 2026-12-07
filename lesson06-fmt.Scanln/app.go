package main

import (
	"bufio"
	"fmt"
	"os"
)

var address = "123 Main St" // use var to declare a variable with a specific type

func main() {
	var name string = "John Doe"
	fmt.Println("Vui long nhap ho va ten: ")
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		name = scanner.Text()
	}
	fmt.Println("Xin chao, " + name + "!")
}
