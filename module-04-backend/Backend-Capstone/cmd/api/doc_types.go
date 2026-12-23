package main

import (
	"github.com/MinteTolosa/addis-eats-backend/internal/menu"
	"github.com/MinteTolosa/addis-eats-backend/internal/order"
)

type DishListResponse struct {
	Data []menu.Dish    `json:"data"`
	Meta map[string]any `json:"meta"`
}

type DishResponse struct {
	Data menu.Dish `json:"data"`
}

type OrderResponse struct {
	Data order.Order `json:"data"`
}

type ErrorResponse struct {
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

type ValidationErrorResponse struct {
	Error struct {
		Message string            `json:"message"`
		Fields  map[string]string `json:"fields"`
	} `json:"error"`
}
