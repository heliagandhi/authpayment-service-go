package controllers

import (
	"net/http"
	"strings"
	"time"

	"authpayment-service-go/request"
	"authpayment-service-go/response"
	"authpayment-service-go/services"
	"authpayment-service-go/utils"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	authService *services.AuthService
}

func NewAuthController() *AuthController {
	return &AuthController{
		authService: services.NewAuthService(),
	}
}

func (ac *AuthController) Register(c *gin.Context) {

	var req request.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		utils.ErrorResponse(
			c,
			http.StatusBadRequest,
			"invalid request body",
		)

		return
	}

	err := ac.authService.Register(req)

	if err != nil {

		utils.ErrorResponse(
			c,
			http.StatusInternalServerError,
			err.Error(),
		)

		return
	}

	resp := response.RegisterResponse{
		Username: req.Username,
	}

	utils.SuccessResponse(
		c,
		"consumer registered successfully",
		resp,
	)
}

func (ac *AuthController) Login(
	c *gin.Context,
) {

	var req request.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		utils.ErrorResponse(
			c,
			http.StatusBadRequest,
			"invalid request body",
		)

		return
	}

	token, expiredAt, err :=
		ac.authService.Login(req)

	if err != nil {

		utils.ErrorResponse(
			c,
			http.StatusUnauthorized,
			err.Error(),
		)

		return
	}

	resp := response.LoginResponse{
		Token:     token,
		ExpiredAt: expiredAt.Format(time.RFC3339),
	}

	utils.SuccessResponse(
		c,
		"login success",
		resp,
	)
}

func (ac *AuthController) Logout(
	c *gin.Context,
) {

	authHeader :=
		c.GetHeader("Authorization")

	parts :=
		strings.Split(authHeader, " ")

	if len(parts) != 2 {

		utils.ErrorResponse(
			c,
			http.StatusUnauthorized,
			"invalid token",
		)

		return
	}

	tokenString := parts[1]

	err :=
		ac.authService.Logout(
			tokenString,
		)

	if err != nil {

		utils.ErrorResponse(
			c,
			http.StatusInternalServerError,
			"logout failed",
		)

		return
	}

	utils.SuccessResponse(
		c,
		"logout success",
		nil,
	)
}