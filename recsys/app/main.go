package main

import (
	"encoding/csv"
	"github.com/gin-gonic/gin"
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
)

type Drink struct {
	ID             int
	Name           string
	Type           string
	AlcoholContent float64
	Acidity        float64
	Country        string
	Image          string
	Description    string
}

var drinks []Drink

func main() {
	// Загружаем данные из CSV
	loadDrinks("data/drinks.csv")

	// Создаем роутер
	r := gin.Default()
	r.Static("/static", "./static")
	r.LoadHTMLGlob("templates/*")

	// Маршруты
	r.GET("/", showIndexPage)
	r.GET("/drink/:id", showDrinkPage)

	// Запуск сервера
	r.Run(":8080")
}

func loadDrinks(filePath string) {
	file, err := os.Open(filePath)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		log.Fatal(err)
	}

	for i, record := range records {
		if i == 0 {
			continue // пропускаем заголовок
		}

		id, _ := strconv.Atoi(record[0])
		alcoholContent, _ := strconv.ParseFloat(record[3], 64)
		acidity, _ := strconv.ParseFloat(record[4], 64)

		drink := Drink{
			ID:             id,
			Name:           record[1],
			Type:           record[2],
			AlcoholContent: alcoholContent,
			Acidity:        acidity,
			Country:        record[5],
			Image:          record[6],
			Description:    record[7],
		}

		drinks = append(drinks, drink)
	}
}

func showIndexPage(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", gin.H{
		"drinks": drinks,
	})
}

func showDrinkPage(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var selectedDrink Drink
	for _, drink := range drinks {
		if drink.ID == id {
			selectedDrink = drink
			break
		}
	}

	recommendedDrinks := getRecommendedDrinks(selectedDrink)

	c.HTML(http.StatusOK, "drink.html", gin.H{
		"drink":             selectedDrink,
		"recommendedDrinks": recommendedDrinks,
	})
}

func computeSimilarity(drink1, drink2 Drink) float64 {
	similarity := 0.0

	if drink1.Type == drink2.Type {
		similarity += 0.4
	}

	alcoholDifference := math.Abs(drink1.AlcoholContent - drink2.AlcoholContent)
	if alcoholDifference <= 5.0 {
		similarity += 0.2 * (1 - (alcoholDifference / 5.0))
	}

	acidityDifference := math.Abs(drink1.Acidity - drink2.Acidity)
	if acidityDifference <= 3.0 {
		similarity += 0.2 * (1 - (acidityDifference / 3.0))
	}

	if drink1.Country == drink2.Country {
		similarity += 0.2
	}

	return similarity
}

func getRecommendedDrinks(selectedDrink Drink) []Drink {
	var recommendations []Drink

	for _, drink := range drinks {
		if drink.ID != selectedDrink.ID {
			if computeSimilarity(selectedDrink, drink) > 0.5 {
				recommendations = append(recommendations, drink)
			}
		}
	}

	return recommendations
}
