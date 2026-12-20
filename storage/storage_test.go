package storage

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sampleDataset(seed *int64) Dataset {
	return Dataset{
		SchemaVersion: SchemaVersion,
		Variant:       VariantID,
		Subject:       "2025",
		Source:        SourceGen,
		CollectedAt:   "2026-12-20T16:26:11+02:00",
		Unit:          UnitPLN,
		Seed:          seed,
		Values:        []float64{200.5, 310.0, 200.5, 450.25, 150.0},
	}
}

func TestSaveAndLoadDataset(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "dataset.json")

	seed := int64(42)
	orig := sampleDataset(&seed)

	raw, err := MarshalDataset(orig)
	if err != nil {
		t.Fatalf("MarshalDataset error: %v", err)
	}
	if err := WriteNewFile(path, raw); err != nil {
		t.Fatalf("WriteNewFile error: %v", err)
	}

	got, err := LoadDataset(path)
	if err != nil {
		t.Fatalf("LoadDataset error: %v", err)
	}
	if got.Subject != orig.Subject || got.CollectedAt != orig.CollectedAt || got.Source != orig.Source {
		t.Fatalf("метадані не збігаються: got=%+v orig=%+v", got, orig)
	}
	if got.Seed == nil || *got.Seed != 42 {
		t.Fatalf("очікувався seed=42, отримано %v", got.Seed)
	}
	if len(got.Values) != len(orig.Values) {
		t.Fatalf("різна довжина values: got=%d orig=%d", len(got.Values), len(orig.Values))
	}
	for i := range orig.Values {
		if got.Values[i] != orig.Values[i] {
			t.Fatalf("values[%d]: got=%v orig=%v", i, got.Values[i], orig.Values[i])
		}
	}
}

func TestLoadDataset_InvalidCases(t *testing.T) {
	dir := t.TempDir()

	cases := []struct {
		name    string
		content string
	}{
		{"empty", "   "},
		{"unknown_field", `{"schema_version":1,"variant":"gold-price-analyzer","subject":"2025","source":"generator","collected_at":"2026-12-20T16:00:00+02:00","unit":"PLN","values":[1,2,3,4,5],"extra":true}`},
		{"second_doc", `{"schema_version":1,"variant":"gold-price-analyzer","subject":"2025","source":"generator","collected_at":"2026-12-20T16:00:00+02:00","unit":"PLN","values":[1,2,3,4,5]} {"a":1}`},
		{"bad_schema", `{"schema_version":2,"variant":"gold-price-analyzer","subject":"2025","source":"generator","collected_at":"2026-12-20T16:00:00+02:00","unit":"PLN","values":[1,2,3,4,5]}`},
		{"too_few_values", `{"schema_version":1,"variant":"gold-price-analyzer","subject":"2025","source":"generator","collected_at":"2026-12-20T16:00:00+02:00","unit":"PLN","values":[1,2,3,4]}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(dir, tc.name+".json")
			if err := os.WriteFile(p, []byte(tc.content), 0644); err != nil {
				t.Fatal(err)
			}
			if _, err := LoadDataset(p); err == nil {
				t.Fatalf("очікувалась помилка для кейсу %q, але отримано nil", tc.name)
			}
		})
	}
}

func TestLoadDataset_ExceedsMaxSize(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "big.json")
	big := bytes.Repeat([]byte(" "), MaxJSONBytes+1)
	if err := os.WriteFile(p, big, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadDataset(p); err == nil || !strings.Contains(err.Error(), "перевищує обмеження розміру") {
		t.Fatalf("очікувалась помилка обмеження розміру, отримано: %v", err)
	}
}

func TestWriteNewFile_NoOverwrite(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "exist.json")
	if err := os.WriteFile(p, []byte("original"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := WriteNewFile(p, []byte("new")); err == nil {
		t.Fatal("очікувалась помилка при спробі перезапису наявного файла")
	}
	got, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "original" {
		t.Fatalf("наявний файл змінено: %q", string(got))
	}
}
func TestDataset_PriceOutOfRange(t *testing.T) {
	dir := t.TempDir()

	// 1. MarshalDataset має відхилити ціну поза діапазоном
	dsLow := sampleDataset(nil)
	dsLow.Values[2] = 99.99

	if _, err := MarshalDataset(dsLow); err == nil {
		t.Fatal("очікувалась помилка MarshalDataset для ціни 99.99")
	} else {
		var pErr *PriceValidationError
		if !errors.As(err, &pErr) {
			t.Fatalf("очікувалась *PriceValidationError, отримано %T: %v", err, err)
		}
		if pErr.Index != 2 || pErr.Value != 99.99 {
			t.Fatalf("неочікувані поля PriceValidationError: %+v", pErr)
		}
	}

	// 2. LoadDataset має відхилити JSON із ціною вище 600.00
	p := filepath.Join(dir, "high_price.json")
	content := `{"schema_version":1,"variant":"gold-price-analyzer","subject":"2025","source":"generator","collected_at":"2026-12-20T16:00:00+02:00","unit":"PLN","values":[200,300,600.01,400,500]}`
	if err := os.WriteFile(p, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadDataset(p); err == nil {
		t.Fatal("очікувалась помилка LoadDataset для ціни 600.01")
	} else {
		var pErr *PriceValidationError
		if !errors.As(err, &pErr) {
			t.Fatalf("очікувалась *PriceValidationError, отримано %T: %v", err, err)
		}
		if pErr.Index != 2 || pErr.Value != 600.01 {
			t.Fatalf("неочікувані поля PriceValidationError: %+v", pErr)
		}
	}
}
