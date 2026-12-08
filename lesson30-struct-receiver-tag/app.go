package main

import (
	"encoding/json"
	"fmt"
)

type GiangVien struct {
	name   string `json:"ho_ten"`
	gender string `json:"gioi_tinh"`
	phone  string `json:"so_dien_thoai"`
}

// pointer receiver
func (gv *GiangVien) showInfo() {
	fmt.Printf("Ho ten: %s\n", (*gv).name)
	fmt.Printf("Gioi tinh: %s\n", (*gv).gender)
	fmt.Printf("So dien thoai: %s\n", (*gv).phone)
}

// value receiver
func (gv GiangVien) showInfoValueReceiver() {
	fmt.Printf("Ho ten: %s\n", gv.name)
	fmt.Printf("Gioi tinh: %s\n", gv.gender)
	fmt.Printf("So dien thoai: %s\n", gv.phone)
}

func (gv *GiangVien) clearInfo() {
	(*gv).name = ""
	(*gv).gender = ""
	(*gv).phone = ""
}

func main() {
	tuanNam := GiangVien{
		name:   "Tuan Nam",
		gender: "Male",
		phone:  "0123456789",
	}

	tuanNam.clearInfo()

	tuanNam.showInfo()

	json, err := json.Marshal(tuanNam)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(string(json))

}
