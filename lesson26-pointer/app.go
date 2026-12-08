package main

import "fmt"

func updateName(name string) string {
	name = "Name"
	return name
}

func main() {
	name := "John"
	fmt.Println("Information")
	fmt.Printf("Data type: %T\n", name)
	fmt.Printf("Memory address: %p\n", &name)

	// tạo con trỏ
	namePtr := &name
	fmt.Printf("Data type %T\n", namePtr)
	fmt.Printf("Value %v\n", *namePtr)
	fmt.Printf("Memory address: %p\n", &namePtr)

	name = updateName(name)
	fmt.Println()

	println("After updateName function call: %s", name)
	println("After updateName function call: %s", &name)

}
