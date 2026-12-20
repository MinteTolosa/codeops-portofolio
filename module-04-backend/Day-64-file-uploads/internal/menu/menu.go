package menu

import (
	"errors"
	"sort"
)

type Dish struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	PriceSantim      int    `json:"price_santim"`
	IsFasting        bool   `json:"is_fasting"`
	RestaurantID     string `json:"restaurant_id"`
	ImageKey         string `json:"image_key,omitempty"`
	ImageContentType string `json:"image_content_type,omitempty"`
}

type DishReader interface {
	All() ([]Dish, error)
	ByID(id string) (Dish, error)
	Page(query Query, page, limit int) ([]Dish, int, error)
}

type DishWriter interface {
	Create(dish Dish) error
	Update(dish Dish) error
}

type DishStore interface {
	DishReader
	DishWriter
}

var ErrAlreadyExists = errors.New("dish already exists")

type Query struct {
	Fasting *bool
	Sort    string
}

var SortFields = []string{
	"name",
	"price",
	"-price",
}

var ErrNotFound = errors.New("dish not found")
var ErrInvalidSort = errors.New("invalid sort option")

func FilterAndSort(dishes []Dish, query Query) ([]Dish, error) {
	filtered := make([]Dish, 0, len(dishes))

	for _, dish := range dishes {
		if query.Fasting != nil && dish.IsFasting != *query.Fasting {
			continue
		}

		filtered = append(filtered, dish)
	}

	switch query.Sort {
	case "name":
		sort.Slice(filtered, func(i, j int) bool {
			return filtered[i].Name < filtered[j].Name
		})

	case "price":
		sort.Slice(filtered, func(i, j int) bool {
			return filtered[i].PriceSantim < filtered[j].PriceSantim
		})

	case "-price":
		sort.Slice(filtered, func(i, j int) bool {
			return filtered[i].PriceSantim > filtered[j].PriceSantim
		})

	case "":

	default:
		return nil, ErrInvalidSort
	}

	return filtered, nil
}

func paginate(dishes []Dish, page, limit int) ([]Dish, int) {
	total := len(dishes)

	offset := (page - 1) * limit

	if offset >= total {
		return []Dish{}, total
	}

	end := offset + limit

	if end > total {
		end = total
	}

	return dishes[offset:end], total
}
