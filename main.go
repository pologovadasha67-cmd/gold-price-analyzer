package main

import (
	"fmt"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/goldprice"
)

func main() {
	// 1. Виводимо паспорт варіанта
	fmt.Println("=== Лабораторна робота № 2 | Варіант 14: Ціна золота ===")
	fmt.Println("Показник: ціна грама золота (PLN) | Діапазон: 100.00 - 600.00 PLN")
	fmt.Println("Категорії: Низька (< 200), Помірна (200-299.99), Висока (300-449.99), Пікова (>= 450)")
	fmt.Println()

	// 2. Запитуємо і перевіряємо кількість значень (від 5 до 100)
	var count int
	for {
		fmt.Print("Введіть кількість спостережень (від 5 до 100): ")
		_, err := fmt.Scan(&count)
		if err != nil {
			fmt.Println("Помилка: потрібно ввести ціле число.")
			var trash string
			fmt.Scanln(&trash)
			continue
		}
		if count < 5 || count > 100 {
			fmt.Println("Помилка: число має бути від 5 до 100.")
			continue
		}
		break
	}

	// 3. Запитуємо і перевіряємо рік аналізу (непорожній рядок)
	var year string
	for {
		fmt.Print("Введіть рік аналізу (наприклад, 2025): ")
		_, err := fmt.Scan(&year)
		if err != nil || year == "" {
			fmt.Println("Помилка: рік не може бути порожнім.")
			continue
		}
		break
	}

	// 4. Отримуємо дані з пакета викладача і перевіряємо помилку
	values, err := goldprice.Generate(count, year)
	if err != nil {
		fmt.Println("Помилка генератора:", err)
		return
	}

	// 5. Перевіряємо контракт даних (кількість та діапазон 100-600)
	if len(values) != count {
		fmt.Printf("Помилка даних: очікувалося %d значень, отримано %d\n", count, len(values))
		return
	}
	for i, v := range values {
		if v < 100.0 || v > 600.0 {
			fmt.Printf("Помилка даних: значення [%d] = %.2f виходить за межі 100-600 PLN\n", i, v)
			return
		}
	}

	// 6. Виводимо отриманий зріз
	fmt.Printf("\nРік аналізу: %s\n", year)
	fmt.Print("Отримані ціни (PLN): [")
	for i, v := range values {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Printf("%.2f", v)
	}
	fmt.Println("]")

	// 7. Рахуємо статистику та розподіляємо за категоріями за один прохід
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

		// Взаємовиключні умови без прогалин між межами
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

	// Виводимо статистику
	fmt.Println("\n--- Статистика ---")
	fmt.Printf("Кількість елементів: %d\n", len(values))
	fmt.Printf("Сума (технічна):     %.2f PLN\n", sum)
	fmt.Printf("Мінімальна ціна:     %.2f PLN\n", minVal)
	fmt.Printf("Максимальна ціна:    %.2f PLN\n", maxVal)
	fmt.Printf("Середня ціна:        %.2f PLN\n", avg)
	percent := (maxVal - minVal) / minVal * 100
	fmt.Printf("Максимальна ціна перевищує мінімальну на %.2f%%\n", percent)
	// 8. Виводимо категорії у фіксованому порядку умови
	fmt.Println("\n--- Розподіл за категоріями ---")
	categoryOrder := []string{"Низька", "Помірна", "Висока", "Пікова"}
	for _, name := range categoryOrder {
		fmt.Printf("%-10s: %d\n", name, categories[name])
	}

	// 9. Пошук повторів — Спосіб 1: Вкладені цикли O(n^2)
	fmt.Println("\n--- Повтори (Спосіб 1: вкладені цикли) ---")
	var nestedRepeats []float64
	var nestedCounts []int

	for i := 0; i < len(values); i++ {
		// Перевіряємо, чи ми вже рахували це число раніше
		alreadyCounted := false
		for _, seen := range nestedRepeats {
			if seen == values[i] {
				alreadyCounted = true
				break
			}
		}
		if alreadyCounted {
			continue
		}

		// Рахуємо, скільки разів values[i] зустрічається у зрізі
		matches := 1
		for j := i + 1; j < len(values); j++ {
			if values[j] == values[i] {
				matches++
			}
		}
		if matches > 1 {
			nestedRepeats = append(nestedRepeats, values[i])
			nestedCounts = append(nestedCounts, matches)
		}
	}

	if len(nestedRepeats) == 0 {
		fmt.Println("Повторюваних цін не знайдено.")
	} else {
		for i := range nestedRepeats {
			fmt.Printf("Ціна %.2f PLN — %d раз(ів)\n", nestedRepeats[i], nestedCounts[i])
		}
	}

	// 10. Пошук повторів — Спосіб 2: Частотний map O(n)
	fmt.Println("\n--- Повтори (Спосіб 2: частотний map) ---")
	freqMap := make(map[float64]int)
	for _, v := range values {
		freqMap[v]++
	}

	printed := make(map[float64]bool)
	hasMapRepeats := false
	for _, v := range values {
		if freqMap[v] > 1 && !printed[v] {
			fmt.Printf("Ціна %.2f PLN — %d раз(ів)\n", v, freqMap[v])
			printed[v] = true
			hasMapRepeats = true
		}
	}
	if !hasMapRepeats {
		fmt.Println("Повторюваних цін не знайдено.")
	}
}
