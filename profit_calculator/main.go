package main

import "fmt"

func main() {
	var revenueAmount float64
	var expenseAmount float64
	var taxAmount float64

	fmt.Print("Enter Revenue Amount: ")
	fmt.Scan(&revenueAmount)
	fmt.Print("Enter Expence Amount: ")
	fmt.Scan(&expenseAmount)
	fmt.Print("Enter Tax Amount: ")
	fmt.Scan(&taxAmount)

	earningBeforeTax := revenueAmount - expenseAmount
	profit := earningBeforeTax - (1 - taxAmount/100)
	earningRatio := earningBeforeTax / profit

	fmt.Println("Profit: ", profit)
	fmt.Println("Earning Before Tax: ", earningBeforeTax)
	fmt.Println("Earning Ratio: ", earningRatio)

}
