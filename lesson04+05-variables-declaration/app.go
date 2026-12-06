package main

import "fmt"

var address = "123 Main St" // use var to declare a variable with a specific type

func main() {
	var name string = "John Doe"
	fmt.Println("Hello, " + name + "!")

	var age int = 30
	fmt.Println("You are", age, "years old.")

	phone := "123-456-7890"
	fmt.Println("Your phone number is", phone)

	var toan, tiengViet, tiengAnh string
	toan = "Toán"
	tiengViet = "Tiếng Việt"
	tiengAnh = "Tiếng Anh"

	fmt.Println("Các môn học của bạn là:", toan, ",", tiengViet, ",", tiengAnh)

	history, geography, biology := "Lịch sử", "Địa lý", "Sinh học"
	fmt.Println("Các môn học khác của bạn là:", history, ",", geography, ",", biology)
}
