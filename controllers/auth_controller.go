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


// Register Consumer
// @Summary Register new consumer
// @Description Register new consumer account
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body request.RegisterRequest true "Register Request"
// @Success 200 {object} response.RegisterResponse
// @Failure 400 {object} map[string]interface{}
// @Router /auth/register [post]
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
		"Consumer Registered Successfully",
		resp,
	)
}


// Login Consumer
// @Summary Login consumer
// @Description Login using username and password
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body request.LoginRequest true "Login Request"
// @Success 200 {object} response.LoginResponse
// @Failure 401 {object} map[string]interface{}
// @Router /auth/login [post]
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
		TokenType: "Bearer",
		ExpiredAt: expiredAt.Format(time.RFC3339),
	}

	utils.SuccessResponse(
		c,
		"Login Successfully",
		resp,
	)
}


// Logout Consumer
// @Summary Logout consumer
// @Description Logout and revoke token
// @Tags Auth
// @Security BearerAuth
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /auth/logout [post]
func (ac *AuthController) Logout(
	c *gin.Context,
) {
	authHeader := c.GetHeader("Authorization")
	parts := strings.Split(authHeader, " ")

	if len(parts) != 2 {
		utils.ErrorResponse(
			c,
			http.StatusUnauthorized,
			"Invalid Token",
		)
		return
	}

	tokenString := parts[1]
	logoutEerr :=
		ac.authService.Logout(
			tokenString,
		)
	if logoutEerr != nil {
		utils.ErrorResponse(
			c,
			http.StatusInternalServerError,
			"Logout Failed",
		)
		return
	}

	utils.SuccessResponse(
		c,
		"Logout Successfully",
		"",
	)
}