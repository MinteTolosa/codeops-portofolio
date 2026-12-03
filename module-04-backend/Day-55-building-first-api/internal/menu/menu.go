package menu

import (
	"errors"
	"sort"
)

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
var ErrInvalidSort = errors.New("invalid sort option")

// Homework 1- Filter and Sorting the Dish

func FilterAndSort(dishes []Dish, fastingOnly bool, sortBy string) ([]Dish, error) {
	filtered := make([]Dish, 0, len(dishes))

	for _, dish := range dishes {
		if fastingOnly && !dish.IsFasting {
			continue
		}

		filtered = append(filtered, dish)
	}

	if sortBy != "" && sortBy != "price" {
		return nil, ErrInvalidSort
	}

	if sortBy == "price" {
		sort.Slice(filtered, func(i, j int) bool {
			return filtered[i].PriceSantim < filtered[j].PriceSantim
		})
	}

	return filtered, nil
}
