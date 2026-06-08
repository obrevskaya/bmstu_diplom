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

	for _, r := range ratings {
		pivotTable[r.IDDrink][r.IDUser] = r.Rating
	}

	return pivotTable, nil
}
