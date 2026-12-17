package jwt

import (
	"github.com/alexey-dobry/medical-service/internal/pkg/model"
	jwtlib "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	jwtlib.RegisteredClaims
	Role model.Role `json:"role"`
	Type TokenType  `json:"typ"`
}

// UserID возвращает идентификатор пользователя, хранящийся в "sub".
func (c Claims) UserID() string {
	return c.Subject
}
