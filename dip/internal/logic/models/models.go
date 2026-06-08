package models

type User struct {
	ID       int
	Login    string
	Password string
}

type Drink struct {
	ID      int
	Name    string
	Type    string
	Country string
	Count   int
	Price   int
	Acidity string
	Abv     float64
}

type Rating struct {
	ID      int
	IDUser  int
	IDDrink int
	Rating  float64
}

type Similarity struct {
	IDDrink1 int
	IDDrink2 int
	Score    float64
}
