package jwt

import (
	"github.com/golang-jwt/jwt/v4"
	"github.com/janghanul090801/GitByeo/entity"
	"os"
	"time"
)

func GenerateJWT(id entity.ID) (string, error) {
	claims := jwt.MapClaims{
		"id":  id,
		"exp": time.Now().Add(time.Hour * 72).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	t, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		return "", err
	}

	return t, nil
}
