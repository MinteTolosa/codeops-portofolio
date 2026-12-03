package main

import (
	"github.com/MinteTolosa/addis-eats-backend/internal/menu"
	"github.com/MinteTolosa/addis-eats-backend/internal/order"
	"log"
)

type application struct {
	logger *log.Logger
	dishes menu.DishReader
	orders order.Store
}
