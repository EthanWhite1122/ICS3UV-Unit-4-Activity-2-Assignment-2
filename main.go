//Author:Ethan WHite
//Version: 1.0.0
//Date: 2025-12-08
//fileoverview: This program will take a starting value ending value and interest rate and tell you how many years it take to get for the start value to the end value

package main

import (
	"fmt"
)

func main() {
	var start, ratePercent, needed float64

	fmt.Print("Enter starting bank amount: ")
	fmt.Scan(&start)

	fmt.Print("Enter yearly interest rate (percent): ")
	fmt.Scan(&ratePercent)

	fmt.Print("Enter amount needed for post-secondary: ")
	fmt.Scan(&needed)

	balance := start
	rate := ratePercent / 100
	years := 0

	for balance < needed {
		balance = balance + (balance * rate)
		years++
	}

	fmt.Println("It will take", years, "years to reach the required amount.")
	fmt.Println("done")
}
