package presenter

import (
	"github.com/golang-jwt/jwt/v4"
	"github.com/janghanul090801/GitByeo/entity"
)

type CustomClaims struct {
	jwt.RegisteredClaims
	ID entity.ID `json:"id"`
}
