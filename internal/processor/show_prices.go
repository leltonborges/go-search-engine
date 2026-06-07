package processor

import (
	"fmt"

	"search-engine/internal/models"

	"github.com/shopspring/decimal"
)

func ShowPriceAVG(priceChannel <-chan models.PriceDetail, done chan<- bool) {
	var totalPrice decimal.Decimal
	var count int32 = 0
	var avgPrice decimal.Decimal
	for p := range priceChannel {
		totalPrice = totalPrice.Add(p.Price)
		count++
		avgPrice = totalPrice.Div(decimal.NewFromInt32(count))
		fmt.Printf(
			"[%s] StoreName: %s| prices: %s\n",
			p.Time.Format("2006-01-02 15:04:05"),
			p.StoreName,
			p.Price.Round(2),
		)
	}
	fmt.Printf("Average prices: %s\n", avgPrice.Round(2))
	done <- true
}
