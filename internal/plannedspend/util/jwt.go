package util

import (
	"time"

	"github.com/DAlba-sudo/plannedspend/internal/core"
	"github.com/DAlba-sudo/plannedspend/internal/types"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func GenerateToken(userid *uuid.UUID, secret []byte) (string, error) {
	claims := &types.JWTClaims{
		UserId: *userid,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

func ValidateToken(tokenStr string) (*types.JWTClaims, error) {
	claims := &types.JWTClaims{}

	token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(core.JWTSecret), nil
	})
	if err != nil {
		return nil, err
	}

	return token.Claims.(*types.JWTClaims), nil
}
