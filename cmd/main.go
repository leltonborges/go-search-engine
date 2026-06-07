package main

import (
	"fmt"
	"search-engine/internal/fetcher"
	"search-engine/internal/processor"
	"time"

	"github.com/shopspring/decimal"
)

func main() {
	startTime := time.Now()

	priceChannel := make(chan decimal.Decimal)

	go fetcher.FetchPrices(priceChannel)

	//go func() {
	processor.ShowPriceAVG(priceChannel)
	//}()

	fmt.Printf("Time: %s\n", time.Since(startTime))
}
