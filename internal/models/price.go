package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type PriceDetail struct {
	StoreName string
	Price     decimal.Decimal
	Time      time.Time
}
