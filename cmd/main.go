package main

import (
	"fmt"
	"search-engine/internal/fetcher"
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

func main() {
	startTime := time.Now()
	var price1, price2, price3 decimal.Decimal
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		price1 = fetcher.FetchPriceFromSite1()
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		price2 = fetcher.FetchPriceFromSite2()
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		price3 = fetcher.FetchPriceFromSite3()
	}()

	wg.Wait()

	fmt.Printf("Price1: %s\n", price1.Round(2))
	fmt.Printf("Price2: %s\n", price2.Round(2))
	fmt.Printf("Price3: %s\n", price3.Round(2))
	fmt.Printf("Time: %s\n", time.Since(startTime))
}
