package fetcher

import (
	"math/rand"
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

func FetchPriceFromSite1() decimal.Decimal {
	randSleep()

	return decimal.NewFromFloat(rand.Float64() * 100)
}

func FetchPriceFromSite2() decimal.Decimal {
	randSleep()

	return decimal.NewFromFloat(rand.Float64() * 100)
}

func FetchPriceFromSite3() decimal.Decimal {
	randSleep()

	return decimal.NewFromFloat(rand.Float64() * 100)
}

func FetchPrices(priceChannel chan<- decimal.Decimal) {
	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		priceChannel <- FetchPriceFromSite1()
	}()

	go func() {
		defer wg.Done()
		priceChannel <- FetchPriceFromSite2()
	}()

	go func() {
		defer wg.Done()
		priceChannel <- FetchPriceFromSite3()
	}()

	go func() {
		wg.Wait()
		close(priceChannel)
	}()

}

func randSleep() {
	n := rand.Intn(5) + 1
	time.Sleep(time.Duration(n) * time.Second)
}
