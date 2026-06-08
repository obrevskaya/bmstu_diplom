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
