package main

import (
	"backend/internal/logic/controllers"
	"backend/internal/logic/models"
	"fmt"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"strconv"
)

var drinks []models.Drink
var ratings []models.Rating

const N = 5

func main() {

	readDrinks, err := controllers.ReadDrinks("deployments/data/drinks.csv")
	if err != nil {
		log.Fatal(err)
	}
	drinks = append(drinks, readDrinks...)

	readRatings, err := controllers.ReadRatings("deployments/data/ratings.csv")
	if err != nil {
		log.Fatal(err)
	}
	ratings = append(ratings, readRatings...)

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

func showIndexPage(c *gin.Context) {
	for _, drink := range drinks {
		fmt.Println("drink:", drink.Name)
	}
	c.HTML(http.StatusOK, "index.html", gin.H{
		"drinks": drinks,
	})
}

func showDrinkPage(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var selectedDrink models.Drink
	for _, drink := range drinks {
		if drink.ID == id {
			selectedDrink = drink
			break
		}
	}

	pivotTable, err := controllers.CreatePivotTable(ratings)
	if err != nil {
		log.Fatal(err)
	}

	similarities := controllers.BuildSimilarityMatrix(pivotTable)

	recommendationID := controllers.RecommendDrinks(selectedDrink.ID, similarities, drinks, N)
	var recommendedDrinks []models.Drink
	for _, drinkID := range recommendationID {
		for _, drink := range drinks {
			if drink.ID == drinkID {
				recommendedDrinks = append(recommendedDrinks, drink)
			}
		}
	}

	c.HTML(http.StatusOK, "drink.html", gin.H{
		"drink":             selectedDrink,
		"recommendedDrinks": recommendedDrinks,
	})
}
