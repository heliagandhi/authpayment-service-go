package controllers

import (
	"net/http"

	"authpayment-service-go/request"
	"authpayment-service-go/response"
	"authpayment-service-go/services"
	"authpayment-service-go/utils"

	"github.com/gin-gonic/gin"
)

type LinkageController struct {
	service *services.LinkageService
}

func NewLinkageController() *LinkageController {
	return &LinkageController{
		service: services.NewLinkageService(),
	}
}


// Link Merchant
// @Summary Link consumer to merchant
// @Tags Linkage
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body request.LinkageRequest true "Linkage Request"
// @Success 200 {object} response.LinkageResponse
// @Router /linkage [post]
func (lc *LinkageController) LinkMerchant(
	c *gin.Context,
) {
	var req request.LinkageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(
			c,
			http.StatusBadRequest,
			"Invalid Request",
		)
		return
	}

	consumerID :=
		c.GetInt("consumer_id")

	linkage, err :=
		lc.service.LinkMerchant(
			consumerID,
			req.MerchantCode,
		)

	if err != nil {
		utils.ErrorResponse(
			c,
			http.StatusBadRequest,
			err.Error(),
		)
		return
	}

	resp :=
		response.LinkageResponse{
			MerchantCode: req.MerchantCode,
			Status:       linkage.Status,
		}

	utils.SuccessResponse(
		c,
		"Merchant Linked Successfully",
		resp,
	)
}