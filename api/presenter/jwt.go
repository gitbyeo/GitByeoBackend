package presenter

import (
	"github.com/GitByeo/GitByeoBackend/entity"
	"github.com/golang-jwt/jwt/v4"
)

type CustomClaims struct {
	jwt.RegisteredClaims
	ID entity.ID `json:"id"`
}
