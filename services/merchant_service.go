package services

import (
	"authpayment-service-go/models"
	"authpayment-service-go/repositories"
	"fmt"
)

type MerchantService struct {
	repo *repositories.MerchantRepository
}

func NewMerchantService() *MerchantService {

	return &MerchantService{
		repo: repositories.NewMerchantRepository(),
	}
}

func (s *MerchantService) Create(
	name string,
	code string,
) (*models.Merchant, error) {

	existing, err :=
		s.repo.GetByCode(code)

	if err == nil && existing != nil {

		return nil, fmt.Errorf(
			"merchant already exists",
		)
	}

	merchant := models.Merchant{
		Name:         name,
		MerchantCode: code,
		Status:       models.MerchantActive,
	}

	err = s.repo.Create(&merchant)

	if err != nil {
		return nil, err
	}

	return &merchant, nil
}

func (s *MerchantService) GetAll() (
	[]models.Merchant,
	error,
) {

	return s.repo.GetAll()
}

func (s *MerchantService) Suspend(
	id int,
) error {

	return s.repo.Suspend(id)
}