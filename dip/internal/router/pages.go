package router

import (
	"bmstu_diplom/internal/logic/controllers"
	"bmstu_diplom/internal/logic/models"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"strconv"
)

const N = 5

var drinks []models.Drink

func ShowIndexPage(c *gin.Context, drinks []models.Drink) {

	c.HTML(http.StatusOK, "index.html", gin.H{
		"drinks": drinks,
	})
}

func ShowDrinkPage(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var selectedDrink models.Drink
	for _, drink := range drinks {
		if drink.ID == id {
			selectedDrink = drink
			break
		}
	}

	drinks, err := controllers.ReadDrinks("deployments/data/drinks.csv")
	if err != nil {
		log.Fatal(err)
	}

	ratings, err := controllers.ReadRatings("deployments/data/ratings.csv")
	if err != nil {
		log.Fatal(err)
	}

	pivotTable, err := controllers.CreatePivotTable(ratings)
	if err != nil {
		log.Fatal(err)
	}

	similarities := controllers.BuildSimilarityMatrix(pivotTable)

	recommendedDrinks := controllers.RecommendDrinks(selectedDrink.ID, similarities, drinks, N)

	c.HTML(http.StatusOK, "drink.html", gin.H{
		"drink":             selectedDrink,
		"recommendedDrinks": recommendedDrinks,
	})
}
