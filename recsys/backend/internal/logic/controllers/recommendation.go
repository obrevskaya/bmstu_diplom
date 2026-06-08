package controllers

import (
	"backend/internal/logic/models"
	"fmt"
	"sort"
)

func RecommendDrinks(IDDrink int, similarities []models.Similarity, drinks []models.Drink, topN int) []int {

	var recommendations []int
	var recs []models.Similarity

	for _, similarity := range similarities {
		if similarity.IDDrink1 == IDDrink {
			recs = append(recs, similarity)
		}
	}

	sort.Slice(recs, func(i, j int) bool {
		return recs[i].Score > recs[j].Score
	})

	for _, drink := range drinks {
		if drink.Count == 0 {
			removeElement(recs, drink.ID)
		}
	}

	if len(recs) > topN {
		recs = recs[:topN]
	}

	for _, rec := range recs {
		recommendations = append(recommendations, rec.IDDrink2)
	}

	return recommendations
}

func PrintRecommendations(idDrink int, recommendations []int, drinks []*models.Drink) {
	fmt.Printf("Recommendations for %d:\n", idDrink)

	for _, recommendation := range recommendations {
		fmt.Printf("%15d ", recommendation)
		for _, drink := range drinks {
			if drink.ID == recommendation {
				fmt.Printf("%15s %3d\n", drink.Name, drink.Count)
			}
		}
	}
	fmt.Println("\n")
}
