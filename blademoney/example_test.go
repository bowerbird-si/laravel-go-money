package blademoney_test

import (
	"fmt"

	"github.com/bowerbird-si/goblade"

	"github.com/bowerbird-si/laravel-go-money/blademoney"
)

func Example() {
	engine := goblade.New(blademoney.Options(nil)...)
	out, err := engine.RenderString(`@money(500, "USD") · <x-currency currency="EUR" />`, nil)
	if err != nil {
		panic(err)
	}
	fmt.Println(out)
	// Output:
	// $5.00 · EUR (Euro)
}
