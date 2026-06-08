package main

import (
	"backend/internal/logic/controllers"
	"backend/internal/logic/models"
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"time"
)

func main() {

	file, err := os.Create("users_times.csv")
	if err != nil {
		fmt.Println("Ошибка при создании файла:", err)
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Запись заголовков в файл
	writer.Write([]string{"Users", "Duration"})
	nDrinks := 125
	k := 100
	n := 500

	for nUsers := 100; nUsers <= 5000; nUsers += k {
		if nUsers == 1000 {
			k = 500
		}

		drinks, err := controllers.ReadDrinks("research/data/drinks.csv")
		if err != nil {
			log.Fatal(err)
		}

		ratings, err := controllers.ReadRatingsForResearch("research/data/ratings.csv", nUsers, nDrinks)
		if err != nil {
			log.Fatal(err)
		}

		pivotTable, err := controllers.CreatePivotTable(ratings)
		if err != nil {
			log.Fatal(err)
		}

		var timeRec time.Duration
		for i := 0; i < n; i++ {

			start := time.Now()
			similarities := controllers.BuildSimilarityMatrix(pivotTable)

			recommendationID := controllers.RecommendDrinks(136103, similarities, drinks, 3)
			var recommendedDrinks []models.Drink

			for _, drinkID := range recommendationID {
				for _, drink := range drinks {
					if drink.ID == drinkID {
						recommendedDrinks = append(recommendedDrinks, drink)
					}
				}
			}

			duration := time.Since(start)
			timeRec += duration
		}
		timeRec /= time.Duration(n)
		writer.Write([]string{fmt.Sprintf("%d", nUsers), fmt.Sprintf("%.3f", timeRec.Seconds())})

	}

	fmt.Println("Данные записаны в файл ")
}
