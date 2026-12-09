package main

import "fmt"

func PrintValue[Type any](value Type) Type {
	return value
}

func isEqual[Type comparable](a, b Type) bool {
	return a == b
}

type Box[T any] struct {
	Content     T
	Description T
}

func main() {
	fmt.Println(PrintValue("hello"))

	result := isEqual(5, 5)
	fmt.Println(result)
	result2 := isEqual("Nam", "Tuan")
	fmt.Println(result2)

	stringBox := Box[string]{Content: "Hoc Golang", Description: "xxxxx"}
	intBox := Box[int]{Content: 100, Description: 99}
	fmt.Println(PrintValue(stringBox))
	fmt.Println(PrintValue(intBox))

}
