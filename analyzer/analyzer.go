package analyzer

import "fmt"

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

// CategoryOrder задає фіксований порядок категорій для виводу.
var CategoryOrder = []string{"Низька", "Помірна", "Висока", "Пікова"}

// ValidateData перевіряє контракт даних: кількість та діапазон 100-600 PLN.
func ValidateData(values []float64, expectedCount int) error {
	if len(values) != expectedCount {
		return fmt.Errorf("очікувалося %d значень, отримано %d", expectedCount, len(values))
	}
	for i, v := range values {
		if v < 100.0 || v > 600.0 {
			return fmt.Errorf("значення [%d] = %.2f виходить за межі 100-600 PLN", i, v)
		}
	}
	return nil
}

// CalculateStats обчислює базову статистику та розподіл за категоріями за один прохід.
func CalculateStats(values []float64) (Stats, map[string]int) {
	sum := 0.0
	minVal := values[0]
	maxVal := values[0]

	categories := map[string]int{
		"Низька":  0,
		"Помірна": 0,
		"Висока":  0,
		"Пікова":  0,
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
			categories["Низька"]++
		} else if v < 300.0 {
			categories["Помірна"]++
		} else if v < 450.0 {
			categories["Висока"]++
		} else {
			categories["Пікова"]++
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
