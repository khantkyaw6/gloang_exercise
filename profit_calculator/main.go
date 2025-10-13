package main

import "fmt"

func main() {
	// var revenueAmount float64
	// var expenseAmount float64
	// var taxAmount float64

	// fmt.Print("Enter Revenue Amount: ")
	revenueAmount := outputText("Enter Revenue Amount: ")
	// fmt.Scan(&revenueAmount)

	expenseAmount := outputText("Enter Expence Amount: ")
	// fmt.Print("Enter Expence Amount: ")
	// fmt.Scan(&expenseAmount)

	taxAmount := outputText("Enter Tax Amount: ")
	// fmt.Print("Enter Tax Amount: ")
	// fmt.Scan(&taxAmount)

	earningBeforeTax, profit, earningRatio := calculateProfit(revenueAmount, expenseAmount, taxAmount)

	// earningBeforeTax := revenueAmount - expenseAmount
	// profit := earningBeforeTax - (1 - taxAmount/100)
	// earningRatio := earningBeforeTax / profit

	fmt.Println("Profit: ", profit)
	fmt.Println("Earning Before Tax: ", earningBeforeTax)
	fmt.Println("Earning Ratio: ", earningRatio)

}

func outputText(text string) float64 {
	var userInput float64
	fmt.Print(text)
	fmt.Scan(&userInput)

	return userInput
}

func calculateProfit(revenueAmount, expenseAmount, taxAmount float64) (float64, float64, float64) {
	earningBeforeTax := revenueAmount - expenseAmount
	profit := earningBeforeTax - (1 - taxAmount/100)
	earningRatio := earningBeforeTax / profit

	return earningBeforeTax, profit, earningRatio
}
