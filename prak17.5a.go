package main

import (
	"fmt"
	"math/rand"
)

func main() {
	var n int
	var pizza int

	fmt.Print("Banyak Topping: ")
	fmt.Scan(&n)

	for i := 1; i <= n; i++ {
		x := rand.Float64()
		y := rand.Float64()

		if (x-0.5)*(x-0.5)+(y-0.5)*(y-0.5) <= 0.25 {
			pizza++
		}
	}

	fmt.Println("Topping pada Pizza:", pizza)
}
