package fetcher

import (
	"math/rand"
	"sync"
	"time"

	"search-engine/internal/models"

	"github.com/shopspring/decimal"
)

func FetchPriceFromSite1() models.PriceDetail {
	randSleep()

	return models.PriceDetail{
		StoreName: "Demo #1",
		Price:     decimal.NewFromFloat(rand.Float64() * 100),
		Time:      time.Now(),
	}
}

func FetchPriceFromSite2() models.PriceDetail {
	randSleep()
	return models.PriceDetail{
		StoreName: "Demo #2",
		Price:     decimal.NewFromFloat(rand.Float64() * 100),
		Time:      time.Now(),
	}
}

func FetchPriceFromSite3() models.PriceDetail {
	randSleep()

	return models.PriceDetail{
		StoreName: "Demo #3",
		Price:     decimal.NewFromFloat(rand.Float64() * 100),
		Time:      time.Now(),
	}
}

func FetchPrices(priceChannel chan<- models.PriceDetail) {
	var wg sync.WaitGroup
	wg.Add(4)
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
		defer wg.Done()
		fetchAndSendMultiPrices(priceChannel)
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

func randPrices() decimal.Decimal {
	randSleep()
	n := rand.Float64()
	return decimal.NewFromFloat(n * 100)
}

func fetchAndSendMultiPrices(priceChannel chan<- models.PriceDetail) {

	prices := []decimal.Decimal{
		randPrices(),
		randPrices(),
		randPrices(),
	}

	for _, price := range prices {
		priceChannel <- models.PriceDetail{
			StoreName: "Demo #5",
			Price:     price,
			Time:      time.Now(),
		}
	}
}
