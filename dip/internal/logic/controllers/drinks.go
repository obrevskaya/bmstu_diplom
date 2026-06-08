func ReadDrinks(filename string) ([]models.Drink, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("error opening file: %v", err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = ','
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("error reading file: %v", err)
	}
	var drinks []models.Drink
	for i, record := range records {
		id, err := strconv.Atoi(record[0])
		if err != nil {
			return nil, fmt.Errorf("error converting: %v", err)
		}
		abv, err := strconv.ParseFloat(record[6], 64)
		if err != nil {
			return nil, fmt.Errorf("error converting: %v", err)
		}
		rand.Seed(time.Now().UnixNano())
		d.CreateDrinks(drinks, models.Drink{
			ID:      id,
			Name:    record[1],
			Type:    record[2],
			Country: record[10],
			Abv:     abv,
			Acidity: record[8],
			Price:   rand.Intn(10000),
		})
	}
	return drinks, nil
}