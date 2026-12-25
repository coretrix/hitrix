package helper

import (
	"fmt"
	"math"

	"github.com/bojanz/currency"
)

const (
	unit = 1000
)

type Price int64

func (c Price) Float() float64 {
	return float64(c) / unit
}

func (c Price) Units() int64 {
	return int64(c)
}

func (c Price) String() string {
	return fmt.Sprintf("%.2f", c.Float())
}

func (c Price) StringWithCurrency(currencySymbol string) string {
	return fmt.Sprintf("%.2f "+currencySymbol, c.Float())
}

func (c Price) StringByLocale(locale, inCurrency string) (string, error) {
	amount, err := currency.NewAmount(c.String(), inCurrency)
	if err != nil {
		return "", err
	}

	return currency.NewFormatter(currency.NewLocale(locale)).Format(amount), nil
}

func NewPrice(amount float64) Price {
	return Price(amount * unit)
}

// NewTotalPrice panics if the amount is not finite or the calculation exceeds int64.
func NewTotalPrice(amount float64, quantity uint64) Price {
	scaledAmount := amount * unit
	if math.IsNaN(scaledAmount) || math.IsInf(scaledAmount, 0) ||
		scaledAmount < float64(math.MinInt64) || scaledAmount >= -float64(math.MinInt64) {
		panic("NewTotalPrice: amount is not a finite price within int64 range")
	}

	if quantity > math.MaxInt64 {
		panic("NewTotalPrice: quantity exceeds int64 range")
	}

	if quantity == 0 {
		return 0
	}

	priceUnits := int64(scaledAmount)

	count := int64(quantity)
	if priceUnits > math.MaxInt64/count || priceUnits < math.MinInt64/count {
		panic("NewTotalPrice: total price exceeds int64 range")
	}

	return Price(priceUnits * count)
}

func GetPriceDTO(priceValue float64, priceCurrencyISO4217, countryCodeAlpha2 string) *DTOPrice {
	price := NewPrice(priceValue)

	priceWithCurrency, err := price.StringByLocale(countryCodeAlpha2, priceCurrencyISO4217)
	if err != nil {
		panic(err)
	}

	return &DTOPrice{
		Price:             price.Float(),
		PriceString:       price.String(),
		PriceWithCurrency: priceWithCurrency,
	}
}

type DTOPrice struct {
	Price             float64
	PriceString       string
	PriceWithCurrency string
}
