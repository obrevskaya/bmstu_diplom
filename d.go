func ReadDrinks(filename string) ([]*models.Drink, error) {
	// Открываем CSV файл
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("error opening file: %v", err)
	}
	defer file.Close()

	// Создаем новый CSV-ридер
	reader := csv.NewReader(file)
	reader.Comma = ',' // Устанавливаем разделитель

	// Читаем все записи из CSV файла
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("error reading file: %v", err)
	}

	var drinks []*models.Drink

	// Пропуск заголовка и заполнение данными
	for i, record := range records {
		if i == 0 {
			continue
		}
		id, err := strconv.Atoi(record[0])
		if err != nil {
			return nil, fmt.Errorf("error converting id to int: %v", err)
		}
		rand.Seed(time.Now().UnixNano())

		drinks = append(drinks, &models.Drink{
			ID:      id,
			Name:    record[1],
			Type:    record[1],
			Country: record[10],
			Count:   rand.Intn(5),
		})
	}
	return drinks, nil
}


func ReadRatings(filename string) ([]*models.Rating, error) {
	// Открываем CSV файл
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("error opening file: %v", err)
	}
	defer file.Close()

	// Создаем новый CSV-ридер
	reader := csv.NewReader(file)
	reader.Comma = ',' // Устанавливаем разделитель

	// Читаем все записи из CSV файла
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("error reading file: %v", err)
	}

	var ratings []*models.Rating

	// Пропуск заголовка и заполнение данными
	for i, record := range records {
		if i == 0 {
			continue // Пропуск заголовка
		}
		id, err := strconv.Atoi(record[0])
		if err != nil {
			return nil, fmt.Errorf("error converting id to int: %v", err)
		}

		idUser, err := strconv.Atoi(record[1])
		if err != nil {
			return nil, fmt.Errorf("error converting id to int: %v", err)
		}

		idDrink, err := strconv.Atoi(record[2])
		if err != nil {
			return nil, fmt.Errorf("error converting id to int: %v", err)
		}

		rating, err := strconv.ParseFloat(record[4], 64)
		if err != nil {
			return nil, fmt.Errorf("error converting id to float: %v", err)
		}
		ratings = append(ratings, &models.Rating{
			ID:      id,
			IDUser:  idUser,
			IDDrink: idDrink,
			Rating:  rating,
		})
	}
	return ratings, nil
}

func CreatePivotTable(ratings []*models.Rating) (map[int]map[int]float64, error) {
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

	// Заполняем сводную таблицу данными
	for _, r := range ratings {
		pivotTable[r.IDDrink][r.IDUser] = r.Rating
	}

	return pivotTable, nil
}
