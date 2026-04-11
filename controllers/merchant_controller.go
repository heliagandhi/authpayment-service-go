package controllers

import (
	"net/http"
	"strconv"

	"authpayment-service-go/request"
	"authpayment-service-go/response"
	"authpayment-service-go/services"
	"authpayment-service-go/utils"

	"github.com/gin-gonic/gin"
)

type MerchantController struct {
	service *services.MerchantService
}

func NewMerchantController() *MerchantController {

	return &MerchantController{
		service: services.NewMerchantService(),
	}
}

func (mc *MerchantController) Create(
	c *gin.Context,
) {
	var req request.CreateMerchantRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		utils.ErrorResponse(
			c,
			http.StatusInternalServerError,
			err.Error(),
		)

		return
	}

	merchant, err :=
		mc.service.Create(
			req.Name,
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

	resp := response.MerchantResponse{
		ID:           merchant.ID,
		Name:         merchant.Name,
		MerchantCode: merchant.MerchantCode,
		Status:       merchant.Status,
	}

	utils.SuccessResponse(
		c,
		"merchant created",
		resp,
	)
}

func (mc *MerchantController) GetAll(
	c *gin.Context,
) {

	data, err := mc.service.GetAll()

	if err != nil {

		utils.ErrorResponse(
			c,
			http.StatusInternalServerError,
			err.Error(),
		)

		return
	}

	var resp []response.MerchantResponse

	for _, m := range data {

		resp = append(resp,
			response.MerchantResponse{
				ID:           m.ID,
				Name:         m.Name,
				MerchantCode: m.MerchantCode,
				Status:       m.Status,
			},
		)
	}

	utils.SuccessResponse(
		c,
		"success",
		resp,
	)
}

func (mc *MerchantController) Suspend(
	c *gin.Context,
) {

	id, err :=
		strconv.Atoi(
			c.Param("id"),
		)

	if err != nil {

		utils.ErrorResponse(
			c,
			http.StatusBadRequest,
			"invalid id",
		)

		return
	}

	err = mc.service.Suspend(id)

	if err != nil {

		utils.ErrorResponse(
			c,
			http.StatusInternalServerError,
			err.Error(),
		)

		return
	}

	utils.SuccessResponse(
		c,
		"merchant suspended",
		"",
	)
}