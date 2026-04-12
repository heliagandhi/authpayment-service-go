package utils

import "github.com/gin-gonic/gin"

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

	c.JSON(code, gin.H{
		"status":  "error",
		"message": message,
	})
}