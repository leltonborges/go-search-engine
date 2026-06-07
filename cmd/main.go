package main

import (
	"fmt"
	"search-engine/internal/fetcher"
	"search-engine/internal/processor"
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

func main() {
	startTime := time.Now()

	priceChannel := make(chan decimal.Decimal)
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		priceChannel <- fetcher.FetchPriceFromSite1()
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		priceChannel <- fetcher.FetchPriceFromSite2()
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		priceChannel <- fetcher.FetchPriceFromSite3()
	}()

	go func() {
		wg.Wait()
		close(priceChannel)
	}()

	//go func() {
	processor.ShowPriceAVG(priceChannel)
	//}()

	fmt.Printf("Time: %s\n", time.Since(startTime))
}
