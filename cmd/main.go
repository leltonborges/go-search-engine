package main

import (
	"fmt"
	"time"

	"search-engine/internal/fetcher"
	"search-engine/internal/models"
	"search-engine/internal/processor"
)

func main() {
	startTime := time.Now()

	priceChannel := make(chan models.PriceDetail)
	done := make(chan bool)

	go fetcher.FetchPrices(priceChannel)
	go processor.ShowPriceAVG(priceChannel, done)

	<-done
	close(done)

	fmt.Printf("Time: %s\n", time.Since(startTime))
}
