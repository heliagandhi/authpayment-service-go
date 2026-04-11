package services

import (
	"fmt"

	"authpayment-service-go/models"
	"authpayment-service-go/repositories"
)

type BalanceService struct {
	consumerRepo *repositories.ConsumerRepository
}

func NewBalanceService() *BalanceService {

	return &BalanceService{
		consumerRepo: repositories.NewConsumerRepository(),
	}
}

func (s *BalanceService) GetBalance(
	consumerID int,
	phoneNumber string,
) (*models.Consumer, error) {

	consumer, err :=
		s.consumerRepo.GetByID(
			consumerID,
		)

	if err != nil {
		return nil, err
	}

	// VALIDASI PHONE

	if consumer.PhoneNumber != phoneNumber {

		return nil,
			fmt.Errorf("phone number mismatch")
	}

	return consumer, nil
}