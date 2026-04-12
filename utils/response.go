package utils

import (
	"authpayment-service-go/response"

	"github.com/gin-gonic/gin"
)

func SuccessResponse(
	c *gin.Context,
	message string,
	data interface{},
) {

	c.JSON(200, gin.H{
		"status":  "200",
		"message": message,
		"data":    data,
	})
}

func ErrorResponse(
	c *gin.Context,
	code int,
	message string,
) {
	c.JSON(code, response.ErrorResponse{
		Status:  "error",
		Message: message,
	})
}
