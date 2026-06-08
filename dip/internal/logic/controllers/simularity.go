func MySimilarity(drink1, drink2 models.Drink) float64 {
	similarity := 0.0
	if drink1.Type == drink2.Type {
		similarity += 0.4
	}
	alcoholDifference := math.Abs(drink1.Abv - drink2.Abv)
	if alcoholDifference <= 5.0 {
		similarity += 0.2 * (1 - (alcoholDifference / 5.0))
	}
	if drink1.Acidity == drink2.Acidity {
		similarity += 0.2
	}
	if drink1.Country == drink2.Country {
		similarity += 0.2
	}
	return similarity
}