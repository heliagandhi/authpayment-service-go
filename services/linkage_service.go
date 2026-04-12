package services

import (
	"database/sql"
	"fmt"

	"authpayment-service-go/models"
	"authpayment-service-go/repositories"
)

type LinkageService struct {
	linkageRepo  *repositories.LinkageRepository
	merchantRepo *repositories.MerchantRepository
}

func NewLinkageService() *LinkageService {

	return &LinkageService{
		linkageRepo:  repositories.NewLinkageRepository(),
		merchantRepo: repositories.NewMerchantRepository(),
	}
}

func (s *LinkageService) LinkMerchant(
	consumerID int,
	merchantCode string,
) (*models.ConsumerMerchantLinkage, error) {

	// Find merchant

	merchant, err :=
		s.merchantRepo.GetByCode(
			merchantCode,
		)

	if err != nil {

		return nil,
			fmt.Errorf("Merchant Not Found")
	}

	// Check merchant active

	if merchant.Status !=
		models.MerchantActive {

		return nil,
			fmt.Errorf("Merchant Suspended")
	}

	// Check duplicate linkage

	existing, err :=
		s.linkageRepo.GetLinkage(
			consumerID,
			merchant.ID,
		)

	if err == nil && existing != nil {

		return nil,
			fmt.Errorf("Already Linked Successfully")
	}

	if err != sql.ErrNoRows && err != nil {

		return nil, err
	}

	// Create linkage

	linkage :=
		models.ConsumerMerchantLinkage{
			ConsumerID: consumerID,
			MerchantID: merchant.ID,
			Status:     models.LinkageLinked,
		}

	err = s.linkageRepo.Create(
		&linkage,
	)

	if err != nil {
		return nil, err
	}

	return &linkage, nil
}