package auth

import (
	"errors"

	"github.com/MinteTolosa/addis-eats-backend/internal/user"
	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("invalid phone or password")

const dummyPassword = "dummy-password-for-timing-protection"

type Service struct {
	users     *user.Store
	secret    []byte
	dummyHash []byte
}

func NewService(users *user.Store, secret []byte) (*Service, error) {
	if users == nil {
		return nil, errors.New("user store cannot be nil")
	}

	if len(secret) == 0 {
		return nil, errors.New("JWT secret cannot be empty")
	}

	dummyHash, err := bcrypt.GenerateFromPassword(
		[]byte(dummyPassword),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, err
	}

	return &Service{
		users:     users,
		secret:    secret,
		dummyHash: dummyHash,
	}, nil
}

func (s *Service) Login(
	phone user.Phone,
	password string,
) (string, error) {
	u, err := s.users.ByPhone(phone)

	if err != nil {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash,
			[]byte(password),
		)

		return "", ErrInvalidCredentials
	}

	if !u.PasswordMatches(password) {
		return "", ErrInvalidCredentials
	}

	return NewAccessToken(u.ID, u.Role, s.secret)
}
