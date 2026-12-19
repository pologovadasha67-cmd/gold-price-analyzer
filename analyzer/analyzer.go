package analyzer

import (
	"fmt"
	"math"
	"strings"
)

const (
	MinPrice = 100.0
	MaxPrice = 600.0
	MinCount = 5
	MaxCount = 100
)

// PriceValidationError описує некоректну ціну у вхідному наборі.
type PriceValidationError struct {
	Index  int
	Value  float64
	Reason string
}

func (e *PriceValidationError) Error() string {
	return fmt.Sprintf("некоректна ціна [%d] = %v PLN: %s", e.Index, e.Value, e.Reason)
}

// PriceCategory представляє предметну категорію ціни золота.
type PriceCategory string

const (
	CategoryLow      PriceCategory = "Низька"
	CategoryModerate PriceCategory = "Помірна"
	CategoryHigh     PriceCategory = "Висока"
	CategoryPeak     PriceCategory = "Пікова"
)

// CategoryOrder задає фіксований порядок категорій для виводу.
var CategoryOrder = []PriceCategory{
	CategoryLow,
	CategoryModerate,
	CategoryHigh,
	CategoryPeak,
}

// GoldPriceSeries зберігає перевірений набір вхідних даних для аналізу.
type GoldPriceSeries struct {
	subject string
	values  []float64
}

// NewGoldPriceSeries створює та перевіряє екземпляр GoldPriceSeries.
func NewGoldPriceSeries(subject string, values []float64) (GoldPriceSeries, error) {
	cleaned := strings.TrimSpace(subject)
	if cleaned == "" {
		return GoldPriceSeries{}, fmt.Errorf("предметний параметр не може бути порожнім")
	}
	if len([]rune(cleaned)) > 100 {
		return GoldPriceSeries{}, fmt.Errorf("предметний параметр занадто довгий (максимум 100 символів)")
	}
	if len(values) < MinCount || len(values) > MaxCount {
		return GoldPriceSeries{}, fmt.Errorf("кількість значень має бути від %d до %d, отримано %d", MinCount, MaxCount, len(values))
	}
	for i, v := range values {
		if math.IsNaN(v) {
			return GoldPriceSeries{}, &PriceValidationError{
				Index:  i,
				Value:  v,
				Reason: "значення є NaN",
			}
		}
		if math.IsInf(v, 0) {
			return GoldPriceSeries{}, &PriceValidationError{
				Index:  i,
				Value:  v,
				Reason: "значення є нескінченністю (Inf)",
			}
		}
		if v < MinPrice || v > MaxPrice {
			return GoldPriceSeries{}, &PriceValidationError{
				Index:  i,
				Value:  v,
				Reason: fmt.Sprintf("виходить за межі %.2f-%.2f PLN", MinPrice, MaxPrice),
			}
		}
	}

	copied := make([]float64, len(values))
	copy(copied, values)

	return GoldPriceSeries{
		subject: cleaned,
		values:  copied,
	}, nil
}

// Subject повертає очищений предметний параметр.
func (s GoldPriceSeries) Subject() string {
	return s.subject
}

// Values повертає копію зрізу цін, щоб зовнішній код не порушував інваріанти.
func (s GoldPriceSeries) Values() []float64 {
	copied := make([]float64, len(s.values))
	copy(copied, s.values)
	return copied
}

// Stats зберігає основні статистичні показники для зрізу цін.
type Stats struct {
	Count         int
	Sum           float64
	Min           float64
	Max           float64
	Average       float64
	MaxOverMinPct float64
}

// Repeat зберігає значення, яке повторюється, та кількість його входжень.
type Repeat struct {
	Value float64
	Count int
}

// AnalysisResult об'єднує всі похідні результати аналізу.
type AnalysisResult struct {
	Stats         Stats
	Categories    map[PriceCategory]int
	RepeatsNested []Repeat
	RepeatsMap    []Repeat
}

// Analyze виконує повний аналіз перевіреного набору цін золота.
func (s GoldPriceSeries) Analyze() AnalysisResult {
	stats, categories := CalculateStats(s.values)
	return AnalysisResult{
		Stats:         stats,
		Categories:    categories,
		RepeatsNested: FindRepeatsNested(s.values),
		RepeatsMap:    FindRepeatsMap(s.values),
	}
}

// CalculateStats обчислює базову статистику та розподіл за категоріями за один прохід.
func CalculateStats(values []float64) (Stats, map[PriceCategory]int) {
	sum := 0.0
	minVal := values[0]
	maxVal := values[0]

	categories := map[PriceCategory]int{
		CategoryLow:      0,
		CategoryModerate: 0,
		CategoryHigh:     0,
		CategoryPeak:     0,
	}

	for _, v := range values {
		sum += v
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}

		if v < 200.0 {
			categories[CategoryLow]++
		} else if v < 300.0 {
			categories[CategoryModerate]++
		} else if v < 450.0 {
			categories[CategoryHigh]++
		} else {
			categories[CategoryPeak]++
		}
	}

	avg := sum / float64(len(values))
	percent := (maxVal - minVal) / minVal * 100

	stats := Stats{
		Count:         len(values),
		Sum:           sum,
		Min:           minVal,
		Max:           maxVal,
		Average:       avg,
		MaxOverMinPct: percent,
	}
	return stats, categories
}

// FindRepeatsNested знаходить повтори за допомогою вкладених циклів O(n^2).
func FindRepeatsNested(values []float64) []Repeat {
	var repeats []Repeat

	for i := 0; i < len(values); i++ {
		alreadyCounted := false
		for _, r := range repeats {
			if r.Value == values[i] {
				alreadyCounted = true
				break
			}
		}
		if alreadyCounted {
			continue
		}

		matches := 1
		for j := i + 1; j < len(values); j++ {
			if values[j] == values[i] {
				matches++
			}
		}
		if matches > 1 {
			repeats = append(repeats, Repeat{Value: values[i], Count: matches})
		}
	}

	return repeats
}

// FindRepeatsMap знаходить повтори за допомогою частотного map O(n).
func FindRepeatsMap(values []float64) []Repeat {
	freqMap := make(map[float64]int)
	for _, v := range values {
		freqMap[v]++
	}

	printed := make(map[float64]bool)
	var repeats []Repeat
	for _, v := range values {
		if freqMap[v] > 1 && !printed[v] {
			repeats = append(repeats, Repeat{Value: v, Count: freqMap[v]})
			printed[v] = true
		}
	}

	return repeats
}
