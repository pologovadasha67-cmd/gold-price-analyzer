package report

import (
	"fmt"
	"html/template"
	"io"
)

// StatsView містить агреговані статистичні показники для відображення.
type StatsView struct {
	Count int
	Sum   float64
	Min   float64
	Max   float64
	Avg   float64
}

// CategoryView представляє одну предметну категорію та її кількість.
type CategoryView struct {
	Name  string
	Count int
}

// RepeatView представляє повторюване значення та частоту його появи.
type RepeatView struct {
	Value float64
	Count int
}

// ItemView представляє одне вихідне значення з 1-based позицією.
type ItemView struct {
	Position int
	Value    float64
}

// ReportView — структура представлення даних для HTML-шаблону.
type ReportView struct {
	Title       string
	Variant     string
	Subject     string
	Source      string
	Mode        string
	CollectedAt string
	GeneratedAt string
	Unit        string
	Stats       StatsView
	Categories  []CategoryView
	Repeats     []RepeatView
	Items       []ItemView
}

// RenderTemplateFile читає HTML-шаблон із файла та записує результат у w.
func RenderTemplateFile(templatePath string, data ReportView, w io.Writer) error {
	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		return fmt.Errorf("не вдалося завантажити шаблон %q: %w", templatePath, err)
	}
	return render(tmpl, data, w)
}

// RenderTemplateString парсить HTML-шаблон із рядка (зручно для тестів) та записує результат у w.
func RenderTemplateString(tmplStr string, data ReportView, w io.Writer) error {
	tmpl, err := template.New("report").Parse(tmplStr)
	if err != nil {
		return fmt.Errorf("помилка розбору шаблону: %w", err)
	}
	return render(tmpl, data, w)
}

func render(tmpl *template.Template, data ReportView, w io.Writer) error {
	if err := tmpl.Execute(w, data); err != nil {
		return fmt.Errorf("помилка рендерингу HTML-звіту: %w", err)
	}
	return nil
}
