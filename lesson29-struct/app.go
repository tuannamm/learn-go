package main

import "fmt"

type GiangVien struct {
	name   string
	gender string
	phone  string
}

func showInfo(gv *GiangVien) {

	fmt.Printf("Ho ten: %s\n", (*gv).name)
	fmt.Printf("Gioi tinh: %s\n", (*gv).gender)
	fmt.Printf("So dien thoai: %s\n", (*gv).phone)
}

func main() {
	tuanNam := GiangVien{
		name:   "Tuan Nam",
		gender: "Male",
		phone:  "0123456789",
	}

	showInfo(&tuanNam)
}
