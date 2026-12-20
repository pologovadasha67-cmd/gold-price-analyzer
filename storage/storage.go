package storage

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"time"
)

const (
	SchemaVersion = 1
	VariantID     = "gold-price-analyzer"
	SourceGen     = "generator"
	UnitPLN       = "PLN"
	MaxJSONBytes  = 1 << 20 // 1 MiB (1 048 576 байтів)
	MinCount      = 5
	MaxCount      = 100
	MinPrice      = 100.0
	MaxPrice      = 600.0
)

// PriceValidationError описує помилку валідації ціни поза допустимим діапазоном.
type PriceValidationError struct {
	Index int
	Value float64
	Min   float64
	Max   float64
}

func (e *PriceValidationError) Error() string {
	return fmt.Sprintf("ціна values[%d] = %.2f PLN поза допустимим діапазоном [%.2f, %.2f]", e.Index, e.Value, e.Min, e.Max)
}

// Dataset представляє первинний набір даних для збереження та повторного офлайн-аналізу.
type Dataset struct {
	SchemaVersion int       `json:"schema_version"`
	Variant       string    `json:"variant"`
	Subject       string    `json:"subject"`
	Source        string    `json:"source"`
	CollectedAt   string    `json:"collected_at"`
	Unit          string    `json:"unit"`
	Seed          *int64    `json:"seed,omitempty"`
	Values        []float64 `json:"values"`
}

// ValidateDataset перевіряє всі вимоги JSON-контракту до предметної валідації.
func ValidateDataset(d Dataset) error {
	if d.SchemaVersion != SchemaVersion {
		return fmt.Errorf("непідтримувана версія схеми: %d (очікується %d)", d.SchemaVersion, SchemaVersion)
	}
	if d.Variant != VariantID {
		return fmt.Errorf("чужий варіант у файлі: %q (очікується %q)", d.Variant, VariantID)
	}
	if strings.TrimSpace(d.Subject) == "" {
		return errors.New("порожній предметний параметр (subject)")
	}
	if d.Source != SourceGen {
		return fmt.Errorf("некоректне походження даних (source): %q (очікується %q)", d.Source, SourceGen)
	}
	if _, err := time.Parse(time.RFC3339, d.CollectedAt); err != nil {
		return fmt.Errorf("некоректний формат часу collected_at (потрібен RFC 3339): %w", err)
	}
	if d.Unit != UnitPLN {
		return fmt.Errorf("некоректна одиниця вимірювання: %q (очікується %q)", d.Unit, UnitPLN)
	}
	if len(d.Values) < MinCount || len(d.Values) > MaxCount {
		return fmt.Errorf("неприпустима кількість значень: %d (допустимо %d–%d)", len(d.Values), MinCount, MaxCount)
	}
	for i, v := range d.Values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("значення [%d] не є скінченним числом", i)
		}
		if v < MinPrice || v > MaxPrice {
			return &PriceValidationError{
				Index: i,
				Value: v,
				Min:   MinPrice,
				Max:   MaxPrice,
			}
		}
	}
	return nil
}

// MarshalDataset перевіряє набір і формує відформатований JSON у пам'яті.
func MarshalDataset(d Dataset) ([]byte, error) {
	if err := ValidateDataset(d); err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("помилка серіалізації JSON: %w", err)
	}
	return append(data, '\n'), nil
}

// LoadDataset безпечно читає та суворо декодує один JSON-документ із файла.
func LoadDataset(path string) (Dataset, error) {
	var empty Dataset

	info, err := os.Stat(path)
	if err != nil {
		return empty, fmt.Errorf("не вдалося відкрити файл %q: %w", path, err)
	}
	if info.IsDir() {
		return empty, fmt.Errorf("шлях %q є каталогом, а не файлом", path)
	}

	f, err := os.Open(path)
	if err != nil {
		return empty, fmt.Errorf("не вдалося відкрити файл %q: %w", path, err)
	}
	defer f.Close()

	// Читаємо на 1 байт більше ліміту, щоб виявити перевищення 1 MiB.
	limited := io.LimitReader(f, MaxJSONBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		return empty, fmt.Errorf("помилка читання файла %q: %w", path, err)
	}
	if len(raw) > MaxJSONBytes {
		return empty, fmt.Errorf("файл %q перевищує обмеження розміру (%d байтів)", path, MaxJSONBytes)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return empty, fmt.Errorf("файл %q порожній", path)
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()

	var ds Dataset
	if err := dec.Decode(&ds); err != nil {
		return empty, fmt.Errorf("помилка декодування JSON у %q: %w", path, err)
	}

	// Перевіряємо, що після першого JSON-документа немає зайвих даних або другого документа.
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return empty, fmt.Errorf("файл %q містить другий JSON-документ або сторонні дані", path)
	}

	if err := ValidateDataset(ds); err != nil {
		return empty, fmt.Errorf("некоректні дані у %q: %w", path, err)
	}

	return ds, nil
}

// WriteNewFile створює новий файл без перезапису наявного (O_CREATE|O_EXCL).
// Не створює відсутні батьківські каталоги. У разі збою запису прибирає неповний файл.
func WriteNewFile(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return fmt.Errorf("не вдалося створити файл %q: %w", path, err)
	}

	if _, err := f.Write(data); err != nil {
		closeErr := f.Close()
		removeErr := os.Remove(path)
		if removeErr != nil {
			return fmt.Errorf("помилка запису у %q: %v (додатково: помилка закриття=%v, помилка прибирання=%v)", path, err, closeErr, removeErr)
		}
		return fmt.Errorf("помилка запису у %q: %w", path, err)
	}

	if err := f.Close(); err != nil {
		if removeErr := os.Remove(path); removeErr != nil {
			return fmt.Errorf("помилка закриття файла %q: %v (помилка прибирання=%v)", path, err, removeErr)
		}
		return fmt.Errorf("помилка закриття файла %q: %w", path, err)
	}

	return nil
}
