package controllers

import (
	"backend/internal/logic/models"
	"encoding/csv"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"time"
)

func ReadDrinks(filename string) ([]models.Drink, error) {
	// Открываем CSV файл
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("error opening file: %v", err)
	}
	defer file.Close()

	// Создаем новый CSV-ридер
	reader := csv.NewReader(file)
	reader.Comma = ',' // Устанавливаем разделитель

	// Читаем все записи из CSV файла
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("error reading file: %v", err)
	}

	var drinks []models.Drink

	// Пропуск заголовка и заполнение данными
	for i, record := range records {
		if i == 0 {
			continue
		}
		id, err := strconv.Atoi(record[0])
		if err != nil {
			return nil, fmt.Errorf("error converting id to int: %v", err)
		}
		abv, err := strconv.ParseFloat(record[6], 64)
		if err != nil {
			return nil, fmt.Errorf("error converting abv to float: %v", err)
		}
		rand.Seed(time.Now().UnixNano())

		drinks = append(drinks, models.Drink{
			ID:      id,
			Name:    record[1],
			Type:    record[2],
			Country: record[10],
			Count:   rand.Intn(100),
			Abv:     abv,
			Acidity: record[8],
			Price:   rand.Intn(10000),
		})
	}
	return drinks, nil
}
