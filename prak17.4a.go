package main

import "fmt"

func main() {
	var n int
	var S, suku, pi float64

	fmt.Print("N suku pertama: ")
	fmt.Scan(&n)

	S = 0

	for i := 1; i <= n; i++ {
		if i%2 == 1 {
			suku = 1.0 / float64(2*i-1)
		} else {
			suku = -1.0 / float64(2*i-1)
		}

		S += suku
	}

	pi = 4 * S

	fmt.Printf("Hasil PI: %.7f\n", pi)
}
