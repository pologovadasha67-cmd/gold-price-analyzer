package analyzer

import (
	"errors"
	"math"
	"testing"
)

func almostEqual(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func TestGoldPriceSeriesAnalyze(t *testing.T) {
	tests := []struct {
		name           string
		subject        string
		values         []float64
		wantErr        bool
		wantMin        float64
		wantMax        float64
		wantAvg        float64
		wantCategories map[PriceCategory]int
		wantRepeats    int
	}{
		{
			name:    "коректний набір з повтором",
			subject: "2025",
			values:  []float64{150.0, 250.0, 350.0, 450.0, 250.0},
			wantErr: false,
			wantMin: 150.0,
			wantMax: 450.0,
			wantAvg: 290.0,
			wantCategories: map[PriceCategory]int{
				CategoryLow:      1,
				CategoryModerate: 2,
				CategoryHigh:     1,
				CategoryPeak:     1,
			},
			wantRepeats: 1,
		},
		{
			name:    "граничні значення категорій без повторів",
			subject: " 2024 ",
			values:  []float64{100.0, 200.0, 299.99, 300.0, 450.0, 600.0},
			wantErr: false,
			wantMin: 100.0,
			wantMax: 600.0,
			wantAvg: 324.998333,
			wantCategories: map[PriceCategory]int{
				CategoryLow:      1,
				CategoryModerate: 2,
				CategoryHigh:     1,
				CategoryPeak:     2,
			},
			wantRepeats: 0,
		},
		{
			name:    "недостатній набір (<5)",
			subject: "2025",
			values:  []float64{150.0, 250.0, 350.0},
			wantErr: true,
		},
		{
			name:    "значення нижче мінімуму (<100)",
			subject: "2025",
			values:  []float64{99.99, 200.0, 300.0, 400.0, 500.0},
			wantErr: true,
		},
		{
			name:    "значення вище максимуму (>600)",
			subject: "2025",
			values:  []float64{150.0, 200.0, 300.0, 400.0, 600.01},
			wantErr: true,
		},
		{
			name:    "порожній subject",
			subject: "   ",
			values:  []float64{150.0, 200.0, 300.0, 400.0, 500.0},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			series, err := NewGoldPriceSeries(tc.subject, tc.values)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("очікувалася помилка, але отримано nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("неочікувана помилка: %v", err)
			}

			res := series.Analyze()
			if !almostEqual(res.Stats.Min, tc.wantMin, 0.001) {
				t.Errorf("Min: очікувалося %.2f, отримано %.2f", tc.wantMin, res.Stats.Min)
			}
			if !almostEqual(res.Stats.Max, tc.wantMax, 0.001) {
				t.Errorf("Max: очікувалося %.2f, отримано %.2f", tc.wantMax, res.Stats.Max)
			}
			if !almostEqual(res.Stats.Average, tc.wantAvg, 0.001) {
				t.Errorf("Average: очікувалося %.4f, отримано %.4f", tc.wantAvg, res.Stats.Average)
			}
			for cat, wantCnt := range tc.wantCategories {
				if res.Categories[cat] != wantCnt {
					t.Errorf("Категорія %s: очікувалося %d, отримано %d", cat, wantCnt, res.Categories[cat])
				}
			}
			if len(res.RepeatsNested) != tc.wantRepeats {
				t.Errorf("RepeatsNested: очікувалося %d, отримано %d", tc.wantRepeats, len(res.RepeatsNested))
			}
			if len(res.RepeatsMap) != tc.wantRepeats {
				t.Errorf("RepeatsMap: очікувалося %d, отримано %d", tc.wantRepeats, len(res.RepeatsMap))
			}
		})
	}
}
func TestNewGoldPriceSeries_PriceValidationError(t *testing.T) {
	tests := []struct {
		name      string
		values    []float64
		wantIndex int
	}{
		{
			name:      "NaN на позиції 2",
			values:    []float64{150.0, 200.0, math.NaN(), 300.0, 400.0},
			wantIndex: 2,
		},
		{
			name:      "+Inf на позиції 0",
			values:    []float64{math.Inf(1), 200.0, 250.0, 300.0, 400.0},
			wantIndex: 0,
		},
		{
			name:      "-Inf на позиції 4",
			values:    []float64{150.0, 200.0, 250.0, 300.0, math.Inf(-1)},
			wantIndex: 4,
		},
		{
			name:      "ціна поза діапазоном на позиції 1",
			values:    []float64{150.0, 650.0, 250.0, 300.0, 400.0},
			wantIndex: 1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewGoldPriceSeries("2025", tc.values)
			if err == nil {
				t.Fatalf("очікувалася помилка PriceValidationError, отримано nil")
			}

			var valErr *PriceValidationError
			if !errors.As(err, &valErr) {
				t.Fatalf("очікувався тип *PriceValidationError, отримано %T: %v", err, err)
			}
			if valErr.Index != tc.wantIndex {
				t.Errorf("Index: очікувалося %d, отримано %d", tc.wantIndex, valErr.Index)
			}
		})
	}
}
