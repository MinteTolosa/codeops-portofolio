package order

import (
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/MinteTolosa/addis-eats-backend/internal/menu"
	"github.com/google/uuid"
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
	StatusCancelled
	StatusRejected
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
	case StatusCancelled:
		return "cancelled"
	case StatusRejected:
		return "rejected"
	default:
		return "unknown"
	}
}

func (s Status) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

type Phone string

func (p Phone) LogValue() slog.Value {
	phone := string(p)

	if len(phone) < 2 {
		return slog.StringValue("REDACTED")
	}

	return slog.StringValue("******" + phone[len(phone)-2:])
}

type Order struct {
	ID           string      `json:"id"`
	UserID       string      `json:"user_id"`
	Area         string      `json:"area"`
	Phone        Phone       `json:"phone"`
	Items        []menu.Dish `json:"items"`
	Total        int         `json:"total_santim"`
	PlacedAt     time.Time   `json:"placed_at"`
	Status       Status      `json:"status"`
	CourierID    string      `json:"courier_id,omitempty"`
	RestaurantID string      `json:"restaurant_id,omitempty"`
}

func (o Order) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", o.ID),
		slog.String("user_id", o.UserID),
		slog.String("area", o.Area),
		slog.Any("phone", o.Phone),
		slog.Any("items", o.Items),
		slog.Int("total_santim", o.Total),
		slog.Time("placed_at", o.PlacedAt),
		slog.String("status", o.Status.String()),
	)
}

func New(area, phone string, items []menu.Dish) Order {
	return Order{
		ID:       uuid.NewString(),
		Area:     area,
		Phone:    Phone(phone),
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
	case "cancelled":
		return StatusCancelled, nil
	case "rejected":
		return StatusRejected, nil
	default:
		return 0, ErrInvalidStatus
	}
}
