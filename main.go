package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/goldprice"
	"github.com/pologovadasha67-cmd/gold-price-analyzer/analyzer"
	"github.com/pologovadasha67-cmd/gold-price-analyzer/report"
	"github.com/pologovadasha67-cmd/gold-price-analyzer/storage"
)

const (
	appVersion          = "1.1.0"
	defaultInputPath    = "dataset.json"
	defaultTemplatePath = "templates/report.html"
)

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
	fmt.Fprintln(w, "gold-price-analyzer — Лабораторна робота № 4 | Варіант 14: Ціна золота")
	fmt.Fprintln(w, "Використання:")
	fmt.Fprintln(w, "  gold-price-analyzer analyze [--mode online] --count <5..100> --subject <рік> [--seed <int64>] [--save <path>] [--report <path>]")
	fmt.Fprintln(w, "  gold-price-analyzer analyze --mode offline [--input <path>] [--report <path>]")
	fmt.Fprintln(w, "  gold-price-analyzer help")
	fmt.Fprintln(w, "  gold-price-analyzer version")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Режими:")
	fmt.Fprintln(w, "  online   — генерація навчальних даних (за замовчуванням)")
	fmt.Fprintln(w, "  offline  — повторний аналіз зі збереженого JSON (за замовчуванням dataset.json)")
	fmt.Fprintln(w, "Примітка: наявні вихідні файли (--save, --report) не перезаписуються.")
}

func runAnalyze(args []string) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	mode := fs.String("mode", "online", "Режим роботи: online або offline")
	count := fs.Int("count", 0, "Кількість спостережень від 5 до 100 (обов'язковий для online)")
	subject := fs.String("subject", "", "Рік аналізу, наприклад 2025 (обов'язковий для online)")
	seed := fs.Int64("seed", 0, "Необов'язковий seed для відтворюваної генерації (тільки online)")
	savePath := fs.String("save", "", "Шлях нового JSON-файла для збереження набору (тільки online)")
	inputPath := fs.String("input", defaultInputPath, "Шлях вхідного JSON-файла (тільки offline)")
	reportPath := fs.String("report", "", "Шлях нового HTML-файла для збереження звіту")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "Помилка: зайві аргументи: %v\n", fs.Args())
		return 2
	}

	seen := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		seen[f.Name] = true
	})

	runMode := strings.TrimSpace(*mode)
	if runMode != "online" && runMode != "offline" {
		fmt.Fprintf(os.Stderr, "Помилка: невідомий режим %q (очікується online або offline).\n", *mode)
		return 2
	}

	if seen["save"] && strings.TrimSpace(*savePath) == "" {
		fmt.Fprintln(os.Stderr, "Помилка: параметр --save не може бути порожнім.")
		return 2
	}
	if seen["input"] && strings.TrimSpace(*inputPath) == "" {
		fmt.Fprintln(os.Stderr, "Помилка: параметр --input не може бути порожнім.")
		return 2
	}
	if seen["report"] && strings.TrimSpace(*reportPath) == "" {
		fmt.Fprintln(os.Stderr, "Помилка: параметр --report не може бути порожнім.")
		return 2
	}

	var ds storage.Dataset

	if runMode == "online" {
		if seen["input"] {
			fmt.Fprintln(os.Stderr, "Помилка: параметр --input заборонений у режимі online.")
			return 2
		}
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
		if seen["save"] && seen["report"] && samePath(*savePath, *reportPath) {
			fmt.Fprintln(os.Stderr, "Помилка: шляхи --save і --report не можуть збігатися.")
			return 2
		}

		var (
			values []float64
			err    error
		)
		if seen["seed"] {
			values, err = goldprice.GenerateWithSeed(*count, cleanedSubject, *seed)
		} else {
			values, err = goldprice.Generate(*count, cleanedSubject)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "Помилка генератора: %v\n", err)
			return 1
		}

		var seedPtr *int64
		if seen["seed"] {
			v := *seed
			seedPtr = &v
		}
		ds = storage.Dataset{
			SchemaVersion: storage.SchemaVersion,
			Variant:       storage.VariantID,
			Subject:       cleanedSubject,
			Source:        storage.SourceGen,
			CollectedAt:   time.Now().Format(time.RFC3339),
			Unit:          storage.UnitPLN,
			Seed:          seedPtr,
			Values:        values,
		}
	} else {
		// offline
		for _, forbidden := range []string{"count", "subject", "seed", "save"} {
			if seen[forbidden] {
				fmt.Fprintf(os.Stderr, "Помилка: параметр --%s заборонений у режимі offline.\n", forbidden)
				return 2
			}
		}
		if seen["report"] && samePath(*inputPath, *reportPath) {
			fmt.Fprintln(os.Stderr, "Помилка: шлях --report не може збігатися з вхідним файлом --input.")
			return 2
		}

		loaded, err := storage.LoadDataset(*inputPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Помилка читання JSON: %v\n", err)
			return 1
		}
		ds = loaded
	}

	// Спільний шлях: валідація -> аналіз -> представлення
	series, err := analyzer.NewGoldPriceSeries(ds.Subject, ds.Values)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Помилка даних: %v\n", err)
		return 1
	}
	result := series.Analyze()

	// Готуємо обидва вихідні буфери в пам'яті до створення файлів.
	var jsonBytes []byte
	if seen["save"] {
		var err error
		jsonBytes, err = storage.MarshalDataset(ds)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Помилка підготовки JSON: %v\n", err)
			return 1
		}
	}

	var htmlBuf bytes.Buffer
	if seen["report"] {
		view := buildReportView(ds, runMode, result)
		if err := report.RenderTemplateFile(defaultTemplatePath, view, &htmlBuf); err != nil {
			fmt.Fprintf(os.Stderr, "Помилка підготовки HTML-звіту: %v\n", err)
			return 1
		}
	}

	// Записуємо файли (JSON першим, потім HTML).
	if seen["save"] {
		if err := storage.WriteNewFile(*savePath, jsonBytes); err != nil {
			fmt.Fprintf(os.Stderr, "Помилка запису JSON: %v\n", err)
			return 1
		}
	}
	if seen["report"] {
		if err := storage.WriteNewFile(*reportPath, htmlBuf.Bytes()); err != nil {
			if seen["save"] {
				fmt.Fprintf(os.Stderr, "Помилка запису HTML (увага: JSON-файл %q уже створено): %v\n", *savePath, err)
			} else {
				fmt.Fprintf(os.Stderr, "Помилка запису HTML: %v\n", err)
			}
			return 1
		}
	}

	printReport(ds, runMode, series, result)
	if seen["save"] {
		fmt.Printf("\nJSON збережено у: %s\n", *savePath)
	}
	if seen["report"] {
		fmt.Printf("HTML-звіт збережено у: %s\n", *reportPath)
	}
	return 0
}

func samePath(a, b string) bool {
	absA, errA := filepath.Abs(a)
	absB, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}
	return strings.EqualFold(filepath.Clean(absA), filepath.Clean(absB))
}

func buildReportView(ds storage.Dataset, mode string, result analyzer.AnalysisResult) report.ReportView {
	categories := make([]report.CategoryView, 0, len(analyzer.CategoryOrder))
	for _, cat := range analyzer.CategoryOrder {
		categories = append(categories, report.CategoryView{
			Name:  string(cat),
			Count: result.Categories[cat],
		})
	}

	repeats := make([]report.RepeatView, 0, len(result.RepeatsMap))
	for _, r := range result.RepeatsMap {
		repeats = append(repeats, report.RepeatView{
			Value: r.Value,
			Count: r.Count,
		})
	}

	items := make([]report.ItemView, 0, len(ds.Values))
	for i, v := range ds.Values {
		items = append(items, report.ItemView{
			Position: i + 1,
			Value:    v,
		})
	}

	return report.ReportView{
		Title:       "Звіт аналізу цін на золото (Варіант 14)",
		Variant:     "Варіант 14 — " + ds.Variant,
		Subject:     ds.Subject,
		Source:      ds.Source,
		Mode:        mode,
		CollectedAt: ds.CollectedAt,
		GeneratedAt: time.Now().Format(time.RFC3339),
		Unit:        ds.Unit,
		Stats: report.StatsView{
			Count: result.Stats.Count,
			Sum:   result.Stats.Sum,
			Min:   result.Stats.Min,
			Max:   result.Stats.Max,
			Avg:   result.Stats.Average,
		},
		Categories: categories,
		Repeats:    repeats,
		Items:      items,
	}
}

func printReport(ds storage.Dataset, mode string, series analyzer.GoldPriceSeries, result analyzer.AnalysisResult) {
	fmt.Println("=== Лабораторна робота № 4 | Варіант 14: Ціна золота (CLI) ===")
	fmt.Println("Показник: ціна грама золота (PLN) | Діапазон: 100.00 - 600.00 PLN")
	fmt.Println("Категорії: Низька (< 200), Помірна (200-299.99), Висока (300-449.99), Пікова (>= 450)")
	fmt.Printf("\nРік аналізу: %s\n", series.Subject())
	fmt.Printf("Режим запуску: %s | Походження даних: %s | Час отримання: %s\n", mode, ds.Source, ds.CollectedAt)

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
