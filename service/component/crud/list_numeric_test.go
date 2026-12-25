package crud

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSelectNumberFilterBounds(t *testing.T) {
	for _, tc := range []struct {
		name    string
		key     uint64
		value   interface{}
		matches bool
	}{
		{"integer", 1, int64(1), true},
		{"maximum integer", math.MaxInt64, int64(math.MaxInt64), true},
		{"wrapped integer", math.MaxUint64, int64(-1), false},
		{"float", 1, float64(1), true},
		{"fractional", 1, 1.9, false},
		{"negative float", math.MaxUint64, float64(-1), false},
		{"float overflow", uint64(math.MaxInt64) + 1, math.Exp2(63), false},
		{"NaN", 1, math.NaN(), false},
		{"infinity", 1, math.Inf(1), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cols := []*Column{{
				Key: "Status", Searchable: true, FilterType: SelectTypeIntString,
				DataIntKeyStringValue: []*IntKeyStringValue{{Key: tc.key, Label: "status"}},
			}}
			result := (&Crud{}).ExtractListParams(cols, &ListRequest{
				Page: new(1), PageSize: new(15), Search: map[string]interface{}{"Status": tc.value},
			})
			_, found := result.NumberFilters["Status"]
			assert.Equal(t, tc.matches, found)

			if tc.matches && tc.key <= math.MaxInt64 {
				assert.Equal(t, int64(tc.key), result.NumberFilters["Status"])
			}
		})
	}
}
