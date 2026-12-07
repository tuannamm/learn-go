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
	// viTri := 1
	// for i := 1; i <= 100; i += 2 {
	// 	if viTri == 3 {
	// 		fmt.Println(i)
	// 		viTri = 1
	// 	} else {
	// 		fmt.Print(i, ", ")
	// 		viTri++
	// 	}
	// }

	// Bai 3
	// var n int
	// fmt.Print("Nhap vao ban cuu chuong can tra cuu: ")
	// fmt.Scanf("%d", &n)

	// fmt.Printf("Bang cuu chuong %d\n", n)
	// for i := 1; i <= 10; i++ {
	// 	fmt.Printf("%d x %d = %d\n", n, i, n*i)
	// }

	var soBatDau int
	var soKetThuc int
	fmt.Print("Nhap vao so bat dau: ")
	fmt.Scanf("%d", &soBatDau)
	fmt.Print("Nhap vao so ket thuc: ")
	fmt.Scanf("%d", &soKetThuc)

	if soBatDau > soKetThuc {
		fmt.Println("So bat dau phai nho hon so ket thuc")
		return
	} else if soBatDau == soKetThuc {
		fmt.Println("So bat dau phai khac so ket thuc")
		return
	} else if soBatDau < 0 || soKetThuc < 0 {
		fmt.Println("So bat dau va so ket thuc phai la so duong")
		return
	}

	for i := soBatDau; i <= soKetThuc; i++ {
		fmt.Printf("Bang cuu chuong %d\n", i)
		for j := 1; j <= 10; j++ {
			fmt.Printf("%d x %d = %d\n", i, j, i*j)
		}
	}
}
