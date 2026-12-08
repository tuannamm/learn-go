package main

import (
	"encoding/json"
	"fmt"
)

type Rectangle struct {
	chieuDai  float32 `json: "chieu_dai"`
	chieuRong float32 `json: "chieu_rong"`
	chuVi     float32 `json: "chu_vi"`
	dienTich  float32 `json: "dien_tich"`
}

func (r *Rectangle) area() float32 {
	return r.chieuDai * r.chieuRong
}

func (r *Rectangle) perimeter() float32 {
	return 2 * (r.chieuDai + r.chieuRong)
}

func main() {
	var hinhChuNhat Rectangle
	fmt.Println("Nhap chieu dai")
	fmt.Scan(&hinhChuNhat.chieuDai)
	fmt.Println("Nhap chieu rong")
	fmt.Scan(&hinhChuNhat.chieuRong)

	hinhChuNhat.chuVi = hinhChuNhat.perimeter()
	hinhChuNhat.dienTich = hinhChuNhat.area()

	result, error := json.Marshal(hinhChuNhat)
	if error != nil {
		fmt.Println("Error:", error)
		return
	}
	fmt.Println(string(result))

}
