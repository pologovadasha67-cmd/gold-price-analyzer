package main

import (
	"flag"
	"fmt"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/goldprice"
	"github.com/pologovadasha67-cmd/gold-price-analyzer/analyzer"
)

func main() {
	countFlag := flag.Int("count", 0, "Кількість спостережень (від 5 до 100)")
	yearFlag := flag.String("year", "", "Рік аналізу (наприклад, 2025)")
	flag.Parse()

	fmt.Println("=== Лабораторна робота № 3 | Варіант 14: Ціна золота (CLI) ===")
	fmt.Println("Показник: ціна грама золота (PLN) | Діапазон: 100.00 - 600.00 PLN")
	fmt.Println("Категорії: Низька (< 200), Помірна (200-299.99), Висока (300-449.99), Пікова (>= 450)")
	fmt.Println()

	count := *countFlag
	if count == 0 {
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
	} else if count < 5 || count > 100 {
		fmt.Println("Помилка: параметр -count має бути від 5 до 100.")
		return
	}

	year := *yearFlag
	if year == "" {
		for {
			fmt.Print("Введіть рік аналізу (наприклад, 2025): ")
			_, err := fmt.Scan(&year)
			if err != nil || year == "" {
				fmt.Println("Помилка: рік не може бути порожнім.")
				continue
			}
			break
		}
	}

	values, err := goldprice.Generate(count, year)
	if err != nil {
		fmt.Println("Помилка генератора:", err)
		return
	}

	if err := analyzer.ValidateData(values, count); err != nil {
		fmt.Println("Помилка даних:", err)
		return
	}

	fmt.Printf("\nРік аналізу: %s\n", year)
	fmt.Print("Отримані ціни (PLN): [")
	for i, v := range values {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Printf("%.2f", v)
	}
	fmt.Println("]")

	stats, categories := analyzer.CalculateStats(values)

	fmt.Println("\n--- Статистика ---")
	fmt.Printf("Кількість елементів: %d\n", stats.Count)
	fmt.Printf("Сума (технічна):     %.2f PLN\n", stats.Sum)
	fmt.Printf("Мінімальна ціна:     %.2f PLN\n", stats.Min)
	fmt.Printf("Максимальна ціна:    %.2f PLN\n", stats.Max)
	fmt.Printf("Середня ціна:        %.2f PLN\n", stats.Average)
	fmt.Printf("Максимальна ціна перевищує мінімальну на %.2f%%\n", stats.MaxOverMinPct)

	fmt.Println("\n--- Розподіл за категоріями ---")
	for _, name := range analyzer.CategoryOrder {
		fmt.Printf("%-10s: %d\n", name, categories[name])
	}

	fmt.Println("\n--- Повтори (Спосіб 1: вкладені цикли) ---")
	printRepeats(analyzer.FindRepeatsNested(values))

	fmt.Println("\n--- Повтори (Спосіб 2: частотний map) ---")
	printRepeats(analyzer.FindRepeatsMap(values))
}

func printRepeats(repeats []analyzer.Repeat) {
	if len(repeats) == 0 {
		fmt.Println("Повторюваних цін не знайдено.")
		return
	}
	for _, r := range repeats {
		fmt.Printf("Ціна %.2f PLN — %d раз(ів)\n", r.Value, r.Count)
	}
}
