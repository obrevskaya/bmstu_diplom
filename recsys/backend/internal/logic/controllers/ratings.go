package controllers

import (
	"backend/internal/logic/models"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
)

func ReadRatings(filename string) ([]models.Rating, error) {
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

	var ratings []models.Rating

	// Пропуск заголовка и заполнение данными
	for i, record := range records {
		if i == 0 {
			continue // Пропуск заголовка
		}
		id, err := strconv.Atoi(record[0])
		if err != nil {
			return nil, fmt.Errorf("error converting id to int: %v", err)
		}

		idUser, err := strconv.Atoi(record[1])
		if err != nil {
			return nil, fmt.Errorf("error converting id to int: %v", err)
		}

		idDrink, err := strconv.Atoi(record[2])
		if err != nil {
			return nil, fmt.Errorf("error converting id to int: %v", err)
		}

		rating, err := strconv.ParseFloat(record[4], 64)
		if err != nil {
			return nil, fmt.Errorf("error converting id to float: %v", err)
		}
		ratings = append(ratings, models.Rating{
			ID:      id,
			IDUser:  idUser,
			IDDrink: idDrink,
			Rating:  rating,
		})
	}
	return ratings, nil
}

func ReadRatingsForResearch(filename string, nUsers int, nDrinks int) ([]models.Rating, error) {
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

	userSet := make(map[int]bool)
	drinkSet := make(map[int]bool)
	k := 0
	kDrink := 0

	for i, record := range records {
		if i == 0 {
			continue // Пропуск заголовка
		}
		idUser, err := strconv.Atoi(record[1])
		if err != nil {
			return nil, fmt.Errorf("error converting id to int: %v", err)
		}

		idDrink, err := strconv.Atoi(record[2])
		if err != nil {
			return nil, fmt.Errorf("error converting id to int: %v", err)
		}

		_, ok := userSet[idUser]
		if !ok && k < nUsers {
			userSet[idUser] = true
			k++
		}

		_, ok = drinkSet[idDrink]
		if !ok && kDrink < nDrinks {
			drinkSet[idDrink] = true
			kDrink++
		}

		if k == nUsers && kDrink == nDrinks {
			break
		}
	}

	fmt.Printf("userSet: %v %v\n", len(userSet), len(drinkSet))

	var ratings []models.Rating

	// Пропуск заголовка и заполнение данными
	for i, record := range records {
		if i == 0 {
			continue // Пропуск заголовка
		}

		idUser, err := strconv.Atoi(record[1])
		if err != nil {
			return nil, fmt.Errorf("error converting id to int: %v", err)
		}

		idDrink, err := strconv.Atoi(record[2])
		if err != nil {
			return nil, fmt.Errorf("error converting id to int: %v", err)
		}

		_, ok := userSet[idUser]
		_, okDrink := drinkSet[idDrink]

		if ok && okDrink {

			id, err := strconv.Atoi(record[0])
			if err != nil {
				return nil, fmt.Errorf("error converting id to int: %v", err)
			}

			rating, err := strconv.ParseFloat(record[4], 64)
			if err != nil {
				return nil, fmt.Errorf("error converting id to float: %v", err)
			}
			ratings = append(ratings, models.Rating{
				ID:      id,
				IDUser:  idUser,
				IDDrink: idDrink,
				Rating:  rating,
			})
		}
	}

	return ratings, nil
}
