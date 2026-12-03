package order

import (
	"errors"
	"time"

	"github.com/MinteTolosa/addis-eats-backend/internal/menu"
)

var ErrUnservedArea = errors.New("delivery area not served")

type Order struct {
	ID       string      `json:"id"`
	Area     string      `json:"area"`
	Phone    string      `json:"phone"`
	Items    []menu.Dish `json:"items"`
	Total    int         `json:"total_santim"`
	PlacedAt time.Time   `json:"placed_at"`
}

func New(area, phone string, items []menu.Dish) Order {
	return Order{
		Area:  area,
		Phone: phone,
		Items: items,
	}
}

func (o *Order) TotalSantim() (int, error) {
	if o.Area != "Bole" && o.Area != "Yeka" {
		return 0, ErrUnservedArea
	}

	var subtotal int

	for _, dish := range o.Items {
		subtotal += dish.PriceSantim
	}

	total := subtotal + (subtotal * 5 / 100)

	o.Total = total

	return total, nil
}
