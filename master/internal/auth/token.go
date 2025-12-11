package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecretKey = []byte("a-very-secret-key-for-cloudsync")

type Role string

const (
	RoleAgent Role = "agent"
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

type CloudSyncClaims struct {
	UserID string `json:"user_id"`
	Role   Role   `json:"role"`
	jwt.RegisteredClaims
}

func GenerateJWT(id string, role Role) (string, error) {
	var expiration time.Duration
	switch role {
	case RoleAgent:
		expiration = time.Hour * 24 * 365 // Agents get long-lived tokens (1 year)
	case RoleAdmin:
		expiration = time.Hour * 24 * 7 // Admins get 1 week
	default:
		expiration = time.Hour * 24 // Users get 1 day (Standard security)
	}

	claims := CloudSyncClaims{
		UserID: id,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "CloudSyncMaster",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtSecretKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, nil
}

func ValidateJWT(tokenString string) (*CloudSyncClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CloudSyncClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return jwtSecretKey, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*CloudSyncClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token claims")
}
