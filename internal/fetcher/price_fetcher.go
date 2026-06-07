package fetcher

import (
	"math/rand"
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

func randSleep() {
	n := rand.Intn(5) + 1
	time.Sleep(time.Duration(n) * time.Second)
}
