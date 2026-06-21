package main

import (
	"fmt"
	"math"
)

func main() {
	var n int

	fmt.Print("N suku pertama: ")
	fmt.Scan(&n)

	S := 0.0

	for i := 1; i <= n; i++ {

		var suku float64
		if i%2 == 1 {
			suku = 1.0 / float64(2*i-1)
		} else {
			suku = -1.0 / float64(2*i-1)
		}

		S += suku
		pi1 := 4 * S

		j := i + 1
		var suku2 float64

		if j%2 == 1 {
			suku2 = 1.0 / float64(2*j-1)
		} else {
			suku2 = -1.0 / float64(2*j-1)
		}

		pi2 := 4 * (S + suku2)

		if math.Abs(pi2-pi1) <= 0.00001 {
			fmt.Printf("Hasil PI: %.10f\n", pi1)
			fmt.Printf("Hasil PI: %.10f\n", pi2)
			fmt.Printf("Pada i ke: %d\n", i)
			break
		}
	}
}
