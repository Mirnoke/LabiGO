// Package save отвечает за сохранение даты
package save

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Stats struct {
	HighScore uint64 `json:"high_score"`
	Language  string `json:"language"`
}

var statsFile = func() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "stats.json"
	}
	dir = filepath.Join(dir, "labigo")

	// perm - владелец может и редактировать и читать, все остальные - нет
	_ = os.MkdirAll(dir, 0o755)

	return filepath.Join(dir, "stats.json")
}()

func LoadFromFile() (Stats, error) {
	// стандарт
	s := Stats{0, "ru"}

	// читаем файл
	data, err := os.ReadFile(statsFile)

	// если ошибка "файл не существует" возвращаем стандарт
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	// если другая ошибка возвращаем ошибку
	if err != nil {
		return s, err
	}

	// переводим из json в go
	err = json.Unmarshal(data, &s)
	return s, err
}

// Save записывает параметры в файл.
func Save(highScore uint64, language string) error {
	// получаем старые данные из файла
	currentStats, err := LoadFromFile()
	if err != nil {
		return err
	}

	// меняем только если рекорд был побит
	beaten := highScore > currentStats.HighScore
	if !beaten {
		highScore = currentStats.HighScore
	}

	// переводим из go в json
	data, err := json.MarshalIndent(Stats{highScore, language}, "", "  ")
	// если ошибка возвращаем ошибку
	if err != nil {
		return err
	}

	// записываем в файл
	// perm - владелец может и редактировать и читать, все остальные - нет
	return os.WriteFile(statsFile, data, 0o644)
}
