package main

import (
	"fmt"
)

const MaxLoanDays = 30

func main() {
	var (
		title  string = "Gopher's handbook"
		author string = "A. Gopher"
		year   int    = 2000
	)
	pages := 352
	price := 7490.50
	fmt.Printf("==Book card==\n"+
		"Title: %s\n"+
		"Author: %s\n"+
		"Year: %d\n"+
		"Pages: %d\n"+
		"Price: %.2f\n"+
		"Max loan days %d\n", title, author, year, pages, price, MaxLoanDays)

	fmt.Printf("0 days: %v\n", wrap(loanPeriodValid(0)))
	fmt.Printf("-2 days: %v\n", wrap(loanPeriodValid(-2)))
	fmt.Println(loanPeriodValid(40))
	fmt.Println(loanPeriodValid(30))
}

func loanPeriodValid(days int) (bool, string) {
	switch {
	case days < 0:
		return false, "Loan period cannot be negative"
	case days == 0:
		return false, "Loan period must be at least 1 day"
	case days > MaxLoanDays:
		return false, "Loan period must be shorter than 30 days"
	default:
		return true, "Valid"
	}
}

func wrap(vs ...interface{}) []interface{} {
	return vs
}
