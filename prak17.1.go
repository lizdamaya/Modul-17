package main

import "fmt"

func main() {
	var dat, jumlah, rerata float64
	var banyak int

	jumlah = 0
	banyak = 0

	fmt.Scan(&dat)

	for dat != 9999 {
		jumlah += dat
		banyak++
		fmt.Scan(&dat)
	}

	if banyak > 0 {
		rerata = jumlah / float64(banyak)
		fmt.Printf("Rerata = %.2f\n", rerata)
	} else {
		fmt.Println("Tidak ada data")
	}
}
