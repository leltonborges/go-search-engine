package main

import (
	"fmt"
	"time"

	"search-engine/internal/fetcher"
	"search-engine/internal/processor"

	"github.com/shopspring/decimal"
)

func main() {
	startTime := time.Now()

	priceChannel := make(chan decimal.Decimal)
	done := make(chan bool)

	go fetcher.FetchPrices(priceChannel)
	go processor.ShowPriceAVG(priceChannel, done)

	<-done

	fmt.Printf("Time: %s\n", time.Since(startTime))
}
