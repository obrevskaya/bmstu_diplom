func ReadRatings(filename string) ([]models.Rating, error) {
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
	var ratings []models.Rating
	for i, record := range records {
		if i == 0 {
			continue
		}
		id, err := strconv.Atoi(record[0])
		if err != nil {
			return nil, fmt.Errorf("error converting: %v", err)
		}
		idDrink, err := strconv.Atoi(record[2])
		if err != nil {
			return nil, fmt.Errorf("error converting: %v", err)
		}
		rating, err := strconv.ParseFloat(record[4], 64)
		if err != nil {
			return nil, fmt.Errorf("error converting: %v", err)
		}
		ratings = append(ratings, models.Rating{
			ID:      id,
			IDUser:  idUser,
			IDDrink: idDrink,
			Rating:  rating,
		})
	}
	return ratings, nil
}