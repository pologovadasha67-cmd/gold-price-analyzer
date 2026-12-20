package report

import (
	"bytes"
	"strings"
	"testing"
)

func TestRenderTemplate_EscapesUntrustedText(t *testing.T) {
	xss := `<script>document.title='НЕБЕЗПЕЧНО'</script>`
	view := ReportView{
		Title:       "Тестовий звіт",
		Variant:     "Варіант 14",
		Subject:     xss,
		Source:      "generator",
		Mode:        "offline",
		CollectedAt: "2026-12-20T16:00:00+02:00",
		GeneratedAt: "2026-12-20T16:05:00+02:00",
		Unit:        "PLN",
		Stats:       StatsView{Count: 5, Sum: 1000, Min: 100, Max: 300, Avg: 200},
		Categories: []CategoryView{
			{Name: "Низька", Count: 0},
			{Name: "Помірна", Count: 5},
		},
		Repeats: nil,
		Items:   []ItemView{{Position: 1, Value: 100}},
	}

	var buf bytes.Buffer
	tmpl := `<h1>{{.Title}}</h1><p>{{.Subject}}</p>{{if not .Repeats}}<span>немає</span>{{end}}`
	if err := RenderTemplateString(tmpl, view, &buf); err != nil {
		t.Fatalf("RenderTemplateString error: %v", err)
	}

	out := buf.String()
	if strings.Contains(out, "<script>") {
		t.Fatalf("небезпечний тег <script> не екрановано у виході: %s", out)
	}
	if !strings.Contains(out, "&lt;script&gt;") {
		t.Fatalf("очікувався екранований &lt;script&gt;, отримано: %s", out)
	}
}

func TestRenderTemplate_BrokenTemplate(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderTemplateString(`{{.UnknownField}}`, ReportView{}, &buf); err == nil {
		t.Fatal("очікувалась помилка для невідомого поля шаблону")
	}
}
