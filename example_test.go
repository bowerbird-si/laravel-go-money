package money_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-money"
)

func Example() {
	usd := money.MustCurrency("USD")

	price, err := money.New(500, usd)
	if err != nil {
		panic(err)
	}
	parts, err := price.Allocate([]int64{1, 1, 1})
	if err != nil {
		panic(err)
	}

	fmt.Println(price.Format())
	fmt.Println(parts[0].Format(), parts[1].Format(), parts[2].Format())
	// Output:
	// $5.00
	// $1.67 $1.67 $1.66
}

func ExampleMoney_FormatLocale() {
	usd := money.MustCurrency("USD")
	amount, err := money.FromDecimal(money.MustDecimal("154848.25895"), usd, false)
	if err != nil {
		panic(err)
	}
	formatted, err := amount.FormatLocale("en_US")
	if err != nil {
		panic(err)
	}
	human, err := amount.FormatForHumans("en_US")
	if err != nil {
		panic(err)
	}
	fmt.Println(formatted)
	fmt.Println(human)
	// Output:
	// $1,548.48
	// $1.55K
}
