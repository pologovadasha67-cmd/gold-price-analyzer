package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/goldprice"
	"github.com/pologovadasha67-cmd/gold-price-analyzer/analyzer"
)

const appVersion = "1.0.0"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		printHelp(os.Stderr)
		fmt.Fprintln(os.Stderr, "\nПомилка: не вказано підкоманду (очікується analyze, help або version).")
		return 2
	}

	switch args[0] {
	case "help", "-h", "--help":
		printHelp(os.Stdout)
		return 0
	case "version":
		fmt.Fprintf(os.Stdout, "gold-price-analyzer v%s (Варіант 14: Ціна золота)\n", appVersion)
		return 0
	case "analyze":
		return runAnalyze(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "Помилка: невідома підкоманда %q.\n", args[0])
		printHelp(os.Stderr)
		return 2
	}
}

func printHelp(w *os.File) {
	fmt.Fprintln(w, "gold-price-analyzer — Лабораторна робота № 3 | Варіант 14: Ціна золота")
	fmt.Fprintln(w, "Використання:")
	fmt.Fprintln(w, "  gold-price-analyzer analyze --count <5..100> --subject <рік> [--seed <int64>]")
	fmt.Fprintln(w, "  gold-price-analyzer help")
	fmt.Fprintln(w, "  gold-price-analyzer version")
}

func runAnalyze(args []string) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	count := fs.Int("count", 0, "Кількість спостережень від 5 до 100 (обов'язковий)")
	subject := fs.String("subject", "", "Рік аналізу, наприклад 2025 (обов'язковий)")
	seed := fs.Int64("seed", 0, "Необов'язковий seed для відтворюваної генерації")

	var hasSeed bool
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "Помилка: зайві аргументи: %v\n", fs.Args())
		return 2
	}

	fs.Visit(func(f *flag.Flag) {
		if f.Name == "seed" {
			hasSeed = true
		}
	})

	if *count < analyzer.MinCount || *count > analyzer.MaxCount {
		fmt.Fprintf(os.Stderr, "Помилка: параметр --count має бути від %d до %d (отримано %d).\n", analyzer.MinCount, analyzer.MaxCount, *count)
		return 2
	}

	cleanedSubject := strings.TrimSpace(*subject)
	if cleanedSubject == "" {
		fmt.Fprintln(os.Stderr, "Помилка: параметр --subject є обов'язковим і не може бути порожнім.")
		return 2
	}
	if len([]rune(cleanedSubject)) > 100 {
		fmt.Fprintln(os.Stderr, "Помилка: параметр --subject не може перевищувати 100 символів.")
		return 2
	}

	var (
		values []float64
		err    error
	)
	if hasSeed {
		values, err = goldprice.GenerateWithSeed(*count, cleanedSubject, *seed)
	} else {
		values, err = goldprice.Generate(*count, cleanedSubject)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Помилка генератора: %v\n", err)
		return 1
	}

	series, err := analyzer.NewGoldPriceSeries(cleanedSubject, values)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Помилка даних: %v\n", err)
		return 1
	}

	result := series.Analyze()
	printReport(series, result)
	return 0
}

func printReport(series analyzer.GoldPriceSeries, result analyzer.AnalysisResult) {
	fmt.Println("=== Лабораторна робота № 3 | Варіант 14: Ціна золота (CLI) ===")
	fmt.Println("Показник: ціна грама золота (PLN) | Діапазон: 100.00 - 600.00 PLN")
	fmt.Println("Категорії: Низька (< 200), Помірна (200-299.99), Висока (300-449.99), Пікова (>= 450)")
	fmt.Printf("\nРік аналізу: %s\n", series.Subject())

	vals := series.Values()
	fmt.Print("Отримані ціни (PLN): [")
	for i, v := range vals {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Printf("%.2f", v)
	}
	fmt.Println("]")

	s := result.Stats
	fmt.Println("\n--- Статистика ---")
	fmt.Printf("Кількість елементів: %d\n", s.Count)
	fmt.Printf("Сума (технічна):     %.2f PLN\n", s.Sum)
	fmt.Printf("Мінімальна ціна:     %.2f PLN\n", s.Min)
	fmt.Printf("Максимальна ціна:    %.2f PLN\n", s.Max)
	fmt.Printf("Середня ціна:        %.2f PLN\n", s.Average)
	fmt.Printf("Максимальна ціна перевищує мінімальну на %.2f%%\n", s.MaxOverMinPct)

	fmt.Println("\n--- Розподіл за категоріями ---")
	for _, cat := range analyzer.CategoryOrder {
		fmt.Printf("%-10s: %d\n", cat, result.Categories[cat])
	}

	fmt.Println("\n--- Повтори (Спосіб 1: вкладені цикли) ---")
	printRepeats(result.RepeatsNested)

	fmt.Println("\n--- Повтори (Спосіб 2: частотний map) ---")
	printRepeats(result.RepeatsMap)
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
