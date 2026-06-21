package main

import "fmt"

func main() {
	var x, s string
	var n int

	fmt.Scan(&x)
	fmt.Scan(&n)

	jumlah := 0
	posisi := 0
	ditemukan := false

	for i := 1; i <= n; i++ {
		fmt.Scan(&s)

		if s == x {
			jumlah++

			if !ditemukan {
				posisi = i
				ditemukan = true
			}
		}
	}

	if ditemukan {
		fmt.Println("Ada")
	} else {
		fmt.Println("Tidak Ada")
	}

	if ditemukan {
		fmt.Println("Posisi:", posisi)
	} else {
		fmt.Println("Tidak ditemukan")
	}

	fmt.Println("Jumlah:", jumlah)

	if jumlah >= 2 {
		fmt.Println("Ya")
	} else {
		fmt.Println("Tidak")
	}
}
