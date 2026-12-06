package order

import (
	"encoding/json"
	"errors"
	"github.com/MinteTolosa/addis-eats-backend/internal/menu"
	"github.com/google/uuid"
	"time"
)

var ErrUnservedArea = errors.New("delivery area not served")
var ErrInvalidStatus = errors.New("invalid order status")
var ErrInvalidTransition = errors.New("invalid order status transition")

type Status int

const (
	StatusPlaced Status = iota
	StatusAccepted
	StatusCooking
	StatusOnTheWay
	StatusDelivered
)

func (s Status) String() string {
	switch s {
	case StatusPlaced:
		return "placed"
	case StatusAccepted:
		return "accepted"
	case StatusCooking:
		return "cooking"
	case StatusOnTheWay:
		return "on_the_way"
	case StatusDelivered:
		return "delivered"
	default:
		return "unknown"
	}
}

func (s Status) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

type Order struct {
	ID       string      `json:"id"`
	Area     string      `json:"area"`
	Phone    string      `json:"phone"`
	Items    []menu.Dish `json:"items"`
	Total    int         `json:"total_santim"`
	PlacedAt time.Time   `json:"placed_at"`
	Status   Status      `json:"status"`
}

func New(area, phone string, items []menu.Dish) Order {
	return Order{
		ID:       uuid.NewString(),
		Area:     area,
		Phone:    phone,
		Items:    items,
		PlacedAt: time.Now(),
		Status:   StatusPlaced,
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
func ParseStatus(value string) (Status, error) {
	switch value {
	case "placed":
		return StatusPlaced, nil
	case "accepted":
		return StatusAccepted, nil
	case "cooking":
		return StatusCooking, nil
	case "on_the_way":
		return StatusOnTheWay, nil
	case "delivered":
		return StatusDelivered, nil
	default:
		return 0, ErrInvalidStatus
	}
}
