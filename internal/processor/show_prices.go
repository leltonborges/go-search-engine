package processor

import (
	"fmt"

	"github.com/shopspring/decimal"
)

func ShowPriceAVG(priceChannel <-chan decimal.Decimal, done chan<- bool) {
	var totalPrice decimal.Decimal
	var count int32 = 0
	for p := range priceChannel {
		totalPrice = totalPrice.Add(p)
		count++
		avgPrice := totalPrice.Div(decimal.NewFromInt32(count))
		fmt.Printf("Current Price: %s | AVG prices: %s\n", p.Round(2), avgPrice.Round(2))
	}
	done <- true
}
