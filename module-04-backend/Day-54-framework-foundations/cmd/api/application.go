package main

import (
	"github.com/MinteTolosa/addis-eats-backend/internal/menu"
	"log"
)

type application struct {
	logger *log.Logger
	dishes menu.DishReader
}
