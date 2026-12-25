package crud

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/coretrix/trixorm"
	"github.com/stretchr/testify/assert"
)

func columns() []*Column {
	return []*Column{
		{
			Key:                      "InputTypeNumber",
			FilterType:               InputTypeNumber,
			Label:                    "Number FilterType",
			Searchable:               true,
			Sortable:                 true,
			Visible:                  true,
			DataStringKeyStringValue: nil,
		},
		{
			Key:                      "MultiSelectTypeArrayNumber",
			FilterType:               MultiSelectTypeArrayNumber,
			Label:                    "ArrayNumber FilterType",
			Searchable:               true,
			Sortable:                 false,
			Visible:                  true,
			DataStringKeyStringValue: nil,
		},
		{
			Key:                      "RangeSliderTypeArrayNumber",
			FilterType:               RangeSliderTypeArrayNumber,
			Label:                    "RangeNumber FilterType",
			Searchable:               true,
			Sortable:                 false,
			Visible:                  true,
			DataStringKeyStringValue: nil,
		}, {
			Key:                      "StringTypeFilterable",
			FilterType:               InputTypeString,
			Label:                    "String FilterType Filterable",
			Searchable:               true,
			Sortable:                 false,
			Visible:                  true,
			DataStringKeyStringValue: nil,
		}, {
			Key:                      "StringTypeSearchable",
			FilterType:               InputTypeString,
			Label:                    "String FilterType Searchable",
			Searchable:               true,
			Sortable:                 true,
			Visible:                  true,
			DataStringKeyStringValue: nil,
		}, {
			Key:                      "ArrayStringType",
			FilterType:               ArrayStringType,
			Label:                    "Array String FilterType",
			Searchable:               true,
			Sortable:                 false,
			Visible:                  true,
			DataStringKeyStringValue: nil,
		}, {
			Key:        "SelectTypeStringString",
			FilterType: SelectTypeStringString,
			Label:      "SelectTypeStringString",
			Searchable: true,
			Sortable:   false,
			Visible:    true,
			DataStringKeyStringValue: []*StringKeyStringValue{{
				Key:   "active",
				Label: "Active",
			}},
		}, {
			Key:        "SelectTypeIntString",
			FilterType: SelectTypeIntString,
			Label:      "SelectTypeIntString",
			Searchable: true,
			Sortable:   false,
			Visible:    true,
			DataIntKeyStringValue: []*IntKeyStringValue{{
				Key:   1,
				Label: "Sofia",
			}},
		}, {
			Key:                      "DateTimePickerTypeDateTime",
			FilterType:               DateTimePickerTypeDateTime,
			Label:                    "Date Time FilterType",
			Searchable:               true,
			Sortable:                 false,
			Visible:                  true,
			DataStringKeyStringValue: nil,
		}, {
			Key:                      "DatePickerTypeDate",
			FilterType:               DatePickerTypeDate,
			Label:                    "Date FilterType",
			Searchable:               true,
			Sortable:                 false,
			Visible:                  true,
			DataStringKeyStringValue: nil,
		}, {
			Key:                      "RangeDateTimePickerTypeArrayDateTime",
			FilterType:               RangeDateTimePickerTypeArrayDateTime,
			Label:                    "Range Date Time FilterType",
			Searchable:               true,
			Sortable:                 false,
			Visible:                  true,
			DataStringKeyStringValue: nil,
		}, {
			Key:                      "RangeDatePickerTypeArrayDate",
			FilterType:               RangeDatePickerTypeArrayDate,
			Label:                    "Range Date FilterType",
			Searchable:               true,
			Sortable:                 false,
			Visible:                  true,
			DataStringKeyStringValue: nil,
		}, {
			Key:                      "CheckboxTypeBoolean",
			FilterType:               CheckboxTypeBoolean,
			Label:                    "Boolean FilterType",
			Searchable:               true,
			Sortable:                 false,
			Visible:                  true,
			DataStringKeyStringValue: nil,
		},
	}
}
func TestExtractListParams(t *testing.T) {
	crud := &Crud{}

	expectedCols := make(map[string]Column)
	for _, column := range columns() {
		expectedCols[column.Key] = *column
	}

	t.Run("Filter By DateRange", func(t *testing.T) {
		crud := &Crud{}
		rangeDateTime := Range{
			From: 1725051600000,
			To:   1725051700000,
		}
		searchParam := crud.ExtractListParams(columns(), &ListRequest{
			Page:     new(1),
			PageSize: new(15),
			Search: map[string]interface{}{
				"RangeDateTimePickerTypeArrayDateTime": rangeDateTime,
			},
		})
		expected := SearchParams{
			Cols:               expectedCols,
			Page:               1,
			PageSize:           15,
			StringORFilters:    map[string]string{},
			TagFilters:         map[string]string{},
			StringFilters:      map[string]string{},
			ArrayStringFilters: map[string][]string{},
			NumberFilters:      map[string]int64{},
			ArrayNumberFilters: map[string][]int64{},
			RangeNumberFilters: map[string][]int64{},
			DateTimeFilters:    map[string]time.Time{},
			DateFilters:        map[string]time.Time{},
			RangeDateTimeFilters: map[string][]time.Time{
				"RangeDateTimePickerTypeArrayDateTime": {time.UnixMilli(rangeDateTime.From), time.UnixMilli(rangeDateTime.To)},
			},
			RangeDateFilters: map[string][]time.Time{},
			BooleanFilters:   map[string]bool{},
			Sort:             map[string]bool{},
		}
		assert.Equal(t, expected, searchParam)
	})

	t.Run("Filter By SelectTypeIntString", func(t *testing.T) {
		searchParam := crud.ExtractListParams(columns(), &ListRequest{
			Page:     new(1),
			PageSize: new(15),
			Search: map[string]interface{}{
				"SelectTypeIntString":    int64(1),
				"SelectTypeStringString": "active",
			},
		})
		expected := SearchParams{
			Cols:                 expectedCols,
			Page:                 1,
			PageSize:             15,
			StringORFilters:      map[string]string{},
			TagFilters:           map[string]string{"SelectTypeStringString": "active"},
			StringFilters:        map[string]string{},
			ArrayStringFilters:   map[string][]string{},
			NumberFilters:        map[string]int64{"SelectTypeIntString": 1},
			ArrayNumberFilters:   map[string][]int64{},
			RangeNumberFilters:   map[string][]int64{},
			DateTimeFilters:      map[string]time.Time{},
			DateFilters:          map[string]time.Time{},
			RangeDateTimeFilters: map[string][]time.Time{},
			RangeDateFilters:     map[string][]time.Time{},
			BooleanFilters:       map[string]bool{},
			Sort:                 map[string]bool{},
		}
		assert.Equal(t, expected, searchParam)
	})

	t.Run("Filter By InputTypeNumber", func(t *testing.T) {
		searchParam := crud.ExtractListParams(columns(), &ListRequest{
			Page:     new(1),
			PageSize: new(15),
			Search: map[string]interface{}{
				"InputTypeNumber": int64(1),
			},
		})
		expected := SearchParams{
			Cols:     expectedCols,
			Page:     1,
			PageSize: 15,

			StringORFilters:      map[string]string{},
			TagFilters:           map[string]string{},
			StringFilters:        map[string]string{},
			ArrayStringFilters:   map[string][]string{},
			NumberFilters:        map[string]int64{"InputTypeNumber": 1},
			ArrayNumberFilters:   map[string][]int64{},
			RangeNumberFilters:   map[string][]int64{},
			DateTimeFilters:      map[string]time.Time{},
			DateFilters:          map[string]time.Time{},
			RangeDateTimeFilters: map[string][]time.Time{},
			RangeDateFilters:     map[string][]time.Time{},
			BooleanFilters:       map[string]bool{},
			Sort:                 map[string]bool{},
		}
		assert.Equal(t, expected, searchParam)
	})

	t.Run("Filter By InputTypeNumber - float", func(t *testing.T) {
		searchParam := crud.ExtractListParams(columns(), &ListRequest{
			Page:     new(1),
			PageSize: new(15),
			Search: map[string]interface{}{
				"InputTypeNumber": float64(1),
			},
		})
		expected := SearchParams{
			Cols:     expectedCols,
			Page:     1,
			PageSize: 15,

			StringORFilters:      map[string]string{},
			TagFilters:           map[string]string{},
			StringFilters:        map[string]string{},
			ArrayStringFilters:   map[string][]string{},
			NumberFilters:        map[string]int64{"InputTypeNumber": 1},
			ArrayNumberFilters:   map[string][]int64{},
			RangeNumberFilters:   map[string][]int64{},
			DateTimeFilters:      map[string]time.Time{},
			DateFilters:          map[string]time.Time{},
			RangeDateTimeFilters: map[string][]time.Time{},
			RangeDateFilters:     map[string][]time.Time{},
			BooleanFilters:       map[string]bool{},
			Sort:                 map[string]bool{},
		}
		assert.Equal(t, expected, searchParam)
	})
	t.Run("Filter By InputTypeNumber - float", func(t *testing.T) {
		searchParam := crud.ExtractListParams(columns(), &ListRequest{
			Page:     new(1),
			PageSize: new(15),
			Search: map[string]interface{}{
				"MultiSelectTypeArrayNumber": []int64{1, 100, 112},
			},
		})
		expected := SearchParams{
			Cols:     expectedCols,
			Page:     1,
			PageSize: 15,

			StringORFilters:      map[string]string{},
			TagFilters:           map[string]string{},
			StringFilters:        map[string]string{},
			ArrayStringFilters:   map[string][]string{},
			NumberFilters:        map[string]int64{},
			ArrayNumberFilters:   map[string][]int64{"MultiSelectTypeArrayNumber": {1, 100, 112}},
			RangeNumberFilters:   map[string][]int64{},
			DateTimeFilters:      map[string]time.Time{},
			DateFilters:          map[string]time.Time{},
			RangeDateTimeFilters: map[string][]time.Time{},
			RangeDateFilters:     map[string][]time.Time{},
			BooleanFilters:       map[string]bool{},
			Sort:                 map[string]bool{},
		}
		assert.Equal(t, expected, searchParam)
	})
	t.Run("Filter By Range number", func(t *testing.T) {
		searchParam := crud.ExtractListParams(columns(), &ListRequest{
			Page:     new(1),
			PageSize: new(15),
			Search: map[string]interface{}{
				"RangeSliderTypeArrayNumber": Range{From: 1, To: 100},
			},
		})
		expected := SearchParams{
			Cols:     expectedCols,
			Page:     1,
			PageSize: 15,

			StringORFilters:      map[string]string{},
			TagFilters:           map[string]string{},
			StringFilters:        map[string]string{},
			ArrayStringFilters:   map[string][]string{},
			NumberFilters:        map[string]int64{},
			ArrayNumberFilters:   map[string][]int64{},
			RangeNumberFilters:   map[string][]int64{"RangeSliderTypeArrayNumber": {1, 100}},
			DateTimeFilters:      map[string]time.Time{},
			DateFilters:          map[string]time.Time{},
			RangeDateTimeFilters: map[string][]time.Time{},
			RangeDateFilters:     map[string][]time.Time{},
			BooleanFilters:       map[string]bool{},
			Sort:                 map[string]bool{},
		}
		assert.Equal(t, expected, searchParam)
	})
	t.Run("Filter By string", func(t *testing.T) {
		searchParam := crud.ExtractListParams(columns(), &ListRequest{
			Page:     new(1),
			PageSize: new(15),
			Search: map[string]interface{}{
				"StringTypeSearchable": "example",
			},
		})
		expected := SearchParams{
			Cols:     expectedCols,
			Page:     1,
			PageSize: 15,

			StringORFilters:      map[string]string{},
			TagFilters:           map[string]string{},
			StringFilters:        map[string]string{"StringTypeSearchable": "example"},
			ArrayStringFilters:   map[string][]string{},
			NumberFilters:        map[string]int64{},
			ArrayNumberFilters:   map[string][]int64{},
			RangeNumberFilters:   map[string][]int64{},
			DateTimeFilters:      map[string]time.Time{},
			DateFilters:          map[string]time.Time{},
			RangeDateTimeFilters: map[string][]time.Time{},
			RangeDateFilters:     map[string][]time.Time{},
			BooleanFilters:       map[string]bool{},
			Sort:                 map[string]bool{},
		}
		assert.Equal(t, expected, searchParam)
	})
	t.Run("Filter By json.Number", func(t *testing.T) {
		searchParam := crud.ExtractListParams(columns(), &ListRequest{
			Page:     new(1),
			PageSize: new(15),
			Search: map[string]interface{}{
				"InputTypeNumber": json.Number("1"),
			},
		})
		expected := SearchParams{
			Cols:     expectedCols,
			Page:     1,
			PageSize: 15,

			StringORFilters:      map[string]string{},
			TagFilters:           map[string]string{},
			StringFilters:        map[string]string{},
			ArrayStringFilters:   map[string][]string{},
			NumberFilters:        map[string]int64{"InputTypeNumber": int64(1)},
			ArrayNumberFilters:   map[string][]int64{},
			RangeNumberFilters:   map[string][]int64{},
			DateTimeFilters:      map[string]time.Time{},
			DateFilters:          map[string]time.Time{},
			RangeDateTimeFilters: map[string][]time.Time{},
			RangeDateFilters:     map[string][]time.Time{},
			BooleanFilters:       map[string]bool{},
			Sort:                 map[string]bool{},
		}
		assert.Equal(t, expected, searchParam)
	})
}

func TestGenerateListRedisSearchQueryFullText(t *testing.T) {
	testCases := []struct {
		name      string
		value     string
		normalize func(interface{}) interface{}
		query     string
	}{
		{name: "empty", value: "", query: ""},
		{name: "spaces", value: "   ", query: ""},
		{name: "unicode whitespace", value: "\t\r\n\u00a0", query: ""},
		{
			name: "empty after normalization", value: "removed",
			normalize: func(interface{}) interface{} { return "" },
			query:     "",
		},
		{
			name: "whitespace after normalization", value: "removed",
			normalize: func(interface{}) interface{} { return " \t" },
			query:     "",
		},
		{name: "contains", value: "CA1234AB", query: "@LicencePlate:*CA1234AB* "},
		{name: "trimmed", value: "  CA1234AB  ", query: "@LicencePlate:*CA1234AB* "},
		{name: "escaped", value: "CA-1234", query: `@LicencePlate:*CA\-1234* `},
		{
			name: "normalized", value: "ca1234ab",
			normalize: func(value interface{}) interface{} { return strings.ToUpper(value.(string)) },
			query:     "@LicencePlate:*CA1234AB* ",
		},
	}

	crudService := &Crud{}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			params := SearchParams{
				StringFilters: map[string]string{"LicencePlate": testCase.value},
				NumberFilters: map[string]int64{"BOMemberID": 42},
				Cols: map[string]Column{
					"LicencePlate": {FullTextSearch: true, Normalize: testCase.normalize},
				},
			}
			expected := trixorm.NewRedisSearchQuery().FilterInt("BOMemberID", 42).QueryRaw(testCase.query)
			assert.Equal(t, expected, crudService.GenerateListRedisSearchQuery(params))
			assert.Equal(t, testCase.value, params.StringFilters["LicencePlate"])
		})
	}
}

func TestGenerateListRedisSearchQueryPreservesEmptyPrefixFilter(t *testing.T) {
	crudService := &Crud{}
	params := SearchParams{
		StringFilters: map[string]string{"Name": "removed"},
		Cols: map[string]Column{
			"Name": {Normalize: func(interface{}) interface{} { return "" }},
		},
	}
	expected := trixorm.NewRedisSearchQuery().QueryFieldPrefixMatch("Name", "")
	assert.Equal(t, expected, crudService.GenerateListRedisSearchQuery(params))
}
