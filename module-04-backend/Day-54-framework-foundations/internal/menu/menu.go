package menu

import "errors"

type Dish struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	PriceSantim int    `json:"price_santim"`
	IsFasting   bool   `json:"is_fasting"`
}

type DishReader interface {
	All() ([]Dish, error)
	ByID(id string) (Dish, error)
}

var ErrNotFound = errors.New("dish not found")
