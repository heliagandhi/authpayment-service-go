package middleware

import (
	"net/http"
	"strings"
	"time"

	"authpayment-service-go/repositories"
	"authpayment-service-go/utils"

	"github.com/gin-gonic/gin"
)

func JWTMiddleware() gin.HandlerFunc {

	return func(c *gin.Context) {

		// GET AUTH HEADER
		authHeader :=
			c.GetHeader("Authorization")

		if authHeader == "" {

			c.JSON(http.StatusUnauthorized,
				gin.H{
					"status":  "error",
					"message": "missing token",
				})

			c.Abort()
			return
		}

		// SPLIT TOKEN
		parts :=
			strings.Split(authHeader, " ")

		if len(parts) != 2 {

			c.JSON(http.StatusUnauthorized,
				gin.H{
					"status":  "error",
					"message": "invalid token format",
				})

			c.Abort()
			return
		}

		tokenString := parts[1]

		// VALIDATE JWT
		consumerID, err :=
			utils.ValidateJWT(tokenString)

		if err != nil {

			c.JSON(http.StatusUnauthorized,
				gin.H{
					"status":  "error",
					"message": "invalid token",
				})

			c.Abort()
			return
		}

		// CHECK SESSION IN DB
		sessionRepo :=
			repositories.NewSessionRepository()

		session, err :=
			sessionRepo.GetByToken(
				tokenString,
			)

		if err != nil {

			c.JSON(http.StatusUnauthorized,
				gin.H{
					"status":  "error",
					"message": "session not found",
				})

			c.Abort()
			return
		}

		// CHECK REVOKED
		if session.RevokedAt != nil {

			c.JSON(http.StatusUnauthorized,
				gin.H{
					"status":  "error",
					"message": "session revoked",
				})

			c.Abort()
			return
		}

		// CHECK EXPIRED
		if time.Now().After(
			session.ExpiredAt,
		) {

			c.JSON(http.StatusUnauthorized,
				gin.H{
					"status":  "error",
					"message": "session expired",
				})

			c.Abort()
			return
		}

		// SAVE consumer_id TO CONTEXT
		c.Set(
			"consumer_id",
			consumerID,
		)

		c.Next()
	}
}