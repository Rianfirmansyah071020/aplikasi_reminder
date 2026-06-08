package utils

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID     int64  `json:"user_id"`
	Level      string `json:"level"`
	InstansiID int64  `json:"instansi_id"`
	jwt.RegisteredClaims
}

func getJWTSecret() []byte {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "change_this_secret_development_only"
	}
	return []byte(secret)
}

func getExpiryDuration() time.Duration {
	exp := os.Getenv("JWT_EXPIRES_IN")
	if exp == "" {
		return 24 * time.Hour
	}
	duration, err := time.ParseDuration(exp)
	if err != nil {
		return 24 * time.Hour
	}
	return duration
}

func TokenExpiryDuration() time.Duration {
	return getExpiryDuration()
}

func GenerateToken(userID int64, level string, instansiID int64) (string, error) {
	expiration := time.Now().Add(getExpiryDuration())
	claims := Claims{
		UserID:     userID,
		Level:      level,
		InstansiID: instansiID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiration),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(getJWTSecret())
}

func ParseToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, jwt.ErrTokenSignatureInvalid
		}
		return getJWTSecret(), nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}
	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, nil
}
