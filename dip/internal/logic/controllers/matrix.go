func BuildSimilarityMatrix(pivotTable map[int]map[int]float64) []models.Similarity {
	var similarities []models.Similarity

	for id1, drink1 := range pivotTable {
		for id2, drink2 := range pivotTable {
			if id1 != id2 {
				var score float64
				if cnt_ratings(id1) < 5 {
					score = MySimilarity(id1, id2)
				} else {
					score = CosineSimilarity(drink1, drink2)
				}
				similarities = append(similarities, models.Similarity{id1, id2, score})
			}
		}
	}

	return similarities
}
