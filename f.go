func RecommendDrinks(IDDrink int, similarities []models.Similarity, drinks []*models.Drink, topN int) []int {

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
