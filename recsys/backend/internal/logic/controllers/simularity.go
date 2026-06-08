package controllers

import (
	"backend/internal/logic/models"
	"math"
)

func removeElement(slice []models.Similarity, value int) []models.Similarity {
	result := make([]models.Similarity, 0, len(slice))

	for _, v := range slice {
		if v.IDDrink2 != value {
			result = append(result, v)
		}
	}

	return result
}

func CreatePivotTable(ratings []models.Rating) (map[int]map[int]float64, error) {
	userSet := make(map[int]bool)
	drinkSet := make(map[int]bool)

	for _, r := range ratings {
		userSet[r.IDUser] = true
		drinkSet[r.IDDrink] = true
	}

	var users []int
	var drinks []int

	for user := range userSet {
		users = append(users, user)
	}

	for drink := range drinkSet {
		drinks = append(drinks, drink)
	}

	pivotTable := make(map[int]map[int]float64)

	for _, drink := range drinks {
		pivotTable[drink] = make(map[int]float64)
		for _, user := range users {
			pivotTable[drink][user] = 0
		}
	}

	// Заполняем сводную таблицу данными
	for _, r := range ratings {
		pivotTable[r.IDDrink][r.IDUser] = r.Rating
	}

	return pivotTable, nil
}

func ComputeSimilarity(drink1, drink2 models.Drink) float64 {
	similarity := 0.0

	// Сходство по типу
	if drink1.Type == drink2.Type {
		similarity += 0.4
	}

	// Сходство по алкогольному содержанию (разница менее 5%)
	alcoholDifference := math.Abs(drink1.Abv - drink2.Abv)
	if alcoholDifference <= 5.0 {
		similarity += 0.2 * (1 - (alcoholDifference / 5.0))
	}

	// Сходство по кислотности
	if drink1.Acidity == drink2.Acidity {
		similarity += 0.2
	}

	// Сходство по стране
	if drink1.Country == drink2.Country {
		similarity += 0.2
	}

	return similarity
}

func CosineSimilarity(drink1, drink2 map[int]float64) float64 {
	var dotProduct, normA, normB float64

	for user, rating1 := range drink1 {
		if rating2, exists := drink2[user]; exists {
			dotProduct += rating1 * rating2
			normA += rating1 * rating1
			normB += rating2 * rating2
		}
	}

	if normA == 0 || normB == 0 {
		return 0
	}
	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}

func BuildSimilarityMatrix(pivotTable map[int]map[int]float64) []models.Similarity {
	var similarities []models.Similarity

	for id1, drink1 := range pivotTable {
		for id2, drink2 := range pivotTable {
			if id1 != id2 {
				score := CosineSimilarity(drink1, drink2)
				similarities = append(similarities, models.Similarity{id1, id2, score})
			}
		}
	}

	return similarities
}
