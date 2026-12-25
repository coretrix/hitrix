package helper_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/coretrix/hitrix/pkg/helper"
)

func TestNewPrice(t *testing.T) {
	price := helper.NewPrice(229.90)

	assert.Equal(t, 229.90, price.Float())
	assert.Equal(t, int64(229900), price.Units())
	assert.Equal(t, "229.90", price.String())
}

func TestNewTotalPrice(t *testing.T) {
	price := helper.NewTotalPrice(10.29, 3)

	assert.Equal(t, 30.87, price.Float())
	assert.Equal(t, int64(30870), price.Units())
	assert.Equal(t, "30.87", price.String())
}

func TestNewTotalPriceBounds(t *testing.T) {
	for _, tc := range []struct {
		name     string
		amount   float64
		quantity uint64
		want     helper.Price
	}{
		{"zero quantity", 10.29, 0, 0},
		{"zero price", 0, math.MaxInt64, 0},
		{"negative price", -10.29, 3, -30870},
		{"maximum total", 0.001, math.MaxInt64, helper.Price(math.MaxInt64)},
		{"negative maximum total", -0.001, math.MaxInt64, helper.Price(-math.MaxInt64)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, helper.NewTotalPrice(tc.amount, tc.quantity))
		})
	}
}

func TestNewTotalPriceRejectsInvalidValues(t *testing.T) {
	for _, tc := range []struct {
		name     string
		amount   float64
		quantity uint64
	}{
		{"NaN", math.NaN(), 1},
		{"positive infinity", math.Inf(1), 1},
		{"negative infinity", math.Inf(-1), 1},
		{"amount overflow", math.MaxFloat64, 1},
		{"positive price boundary", math.Exp2(63) / 1000, 1},
		{"negative price overflow", -math.Exp2(64) / 1000, 1},
		{"quantity overflow", 1, uint64(math.MaxInt64) + 1},
		{"positive multiplication overflow", 0.002, uint64(math.MaxInt64)/2 + 1},
		{"negative multiplication overflow", -0.002, uint64(math.MaxInt64)/2 + 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Panics(t, func() { helper.NewTotalPrice(tc.amount, tc.quantity) })
		})
	}
}
