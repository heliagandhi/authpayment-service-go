package routes

import (
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "authpayment-service-go/docs"

	"authpayment-service-go/controllers"
	"authpayment-service-go/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {

	r := gin.Default()

	r.GET(
		"/swagger/*any",
		ginSwagger.WrapHandler(
			swaggerFiles.Handler,
		),
	)

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	authController := controllers.NewAuthController()
	merchantController := controllers.NewMerchantController()

	api := r.Group("/api/v1")

	auth := api.Group("/auth")
	{
		auth.POST("/register", authController.Register)
		auth.POST("/login", authController.Login)
		auth.POST("/logout", 
			middleware.JWTMiddleware(),
			authController.Logout,
		)
	}
	
	merchant := api.Group("/merchants")
	merchant.Use(middleware.JWTMiddleware())
	{
		merchant.POST("", merchantController.Create)
		merchant.GET("", merchantController.GetAll)
		merchant.PATCH("/:id/suspend", merchantController.Suspend)
	}

	linkageController :=
		controllers.NewLinkageController()
	api.POST(
		"/linkage",
		middleware.JWTMiddleware(),
		linkageController.LinkMerchant,
	)

	topupController :=
		controllers.NewTopupController()
	api.POST(
		"/tranfers-in",
		middleware.JWTMiddleware(),
		topupController.Topup,
	)
	
	balanceController :=
		controllers.NewBalanceController()
	api.POST(
		"/balance",
		middleware.JWTMiddleware(),
		balanceController.GetBalance,
	)

	historyController :=
		controllers.NewHistoryController()
	api.POST(
		"/history",
		middleware.JWTMiddleware(),
		historyController.GetHistory,
	)

	transactionController :=
		controllers.NewTransactionController()
	api.POST(
		"/transactions",
		middleware.JWTMiddleware(),
		transactionController.Create,
	)
	api.POST(
		"/transactions/capture",
		middleware.JWTMiddleware(),
		transactionController.Capture,
	)
	api.POST(
		"/transactions/refund",
		middleware.JWTMiddleware(),
		transactionController.Refund,
	)
	api.POST(
		"/transactions/void",
		middleware.JWTMiddleware(),
		transactionController.Void,
	)
	api.POST(
		"/transactions/inquiry",
		middleware.JWTMiddleware(),
		transactionController.Inquiry,
	)

	protected := api.Group("/")
	protected.Use(middleware.JWTMiddleware())
	{
		protected.GET("/profile", func(c *gin.Context) {

			consumerID, _ :=
				c.Get("consumer_id")

			c.JSON(200, gin.H{
				"message": "authorized",
				"consumer_id": consumerID,
			})

		})
	}

	return r
}