package utils

import (
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateJWT(
	consumerID int,
) (string, time.Time, error) {

	secret := os.Getenv("JWT_SECRET")

	if secret == "" {
		return "", time.Time{},
			fmt.Errorf("JWT_SECRET not set")
	}

	// set expired session
	expiredAt := time.Now().
		Add(10 * time.Minute)

	claims := jwt.MapClaims{
		"consumer_id": consumerID,
		"exp": expiredAt.Unix(),
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	tokenString, err :=
		token.SignedString([]byte(secret))

	return tokenString, expiredAt, err
}

func ValidateJWT(
	tokenString string,
) (int, error) {

	secret := os.Getenv("JWT_SECRET")

	if secret == "" {
		return 0, fmt.Errorf("JWT_SECRET not set")
	}

	token, err := jwt.Parse(
		tokenString,
		func(token *jwt.Token) (interface{}, error) {

			// VALIDATE SIGNING METHOD
			if _, ok :=
				token.Method.(*jwt.SigningMethodHMAC); !ok {

				return nil,
					fmt.Errorf("unexpected signing method")
			}

			return []byte(secret), nil
		},
	)

	if err != nil {
		return 0, err
	}

	claims, ok :=
		token.Claims.(jwt.MapClaims)

	if !ok || !token.Valid {
		return 0, fmt.Errorf("invalid token")
	}

	consumerIDFloat, ok :=
		claims["consumer_id"].(float64)

	if !ok {
		return 0, fmt.Errorf("invalid consumer_id")
	}

	consumerID := int(consumerIDFloat)

	return consumerID, nil
}