package user

import (
	"errors"
	"log/slog"

	"golang.org/x/crypto/bcrypt"
)

type Role string

const (
	RoleCustomer   Role = "customer"
	RoleCourier    Role = "courier"
	RoleRestaurant Role = "restaurant"
)

type Phone string

func (p Phone) LogValue() slog.Value {
	if len(p) < 2 {
		return slog.StringValue("********")
	}

	return slog.StringValue("******" + string(p[len(p)-2:]))
}

type User struct {
	ID           string `json:"id"`
	Phone        Phone  `json:"-"`
	Role         Role   `json:"role"`
	PasswordHash []byte `json:"-"`
}

func (u *User) SetPassword(password string) error {
	if password == "" {
		return errors.New("password cannot be empty")
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return err
	}

	u.PasswordHash = hash
	return nil
}

func (u User) PasswordMatches(password string) bool {
	return bcrypt.CompareHashAndPassword(
		u.PasswordHash,
		[]byte(password),
	) == nil
}

func SeedUsers() ([]User, error) {
	users := []User{
		{
			ID:    "u-almaz",
			Phone: Phone("0911000001"),
			Role:  RoleCustomer,
		},
		{
			ID:    "u-dawit",
			Phone: Phone("0911000002"),
			Role:  RoleCourier,
		},
		{
			ID:    "u-Minte",
			Phone: Phone("0911000003"),
			Role:  RoleRestaurant,
		},
	}

	for i := range users {
		if err := users[i].SetPassword("DemoPass123!"); err != nil {
			return nil, err
		}
	}

	return users, nil
}
