package services

import (
	"authpayment-service-go/config"
	"authpayment-service-go/models"
	"authpayment-service-go/repositories"
	"fmt"
)

type TopupService struct {
	topupRepo   *repositories.TopupRepository
	consumerRepo *repositories.ConsumerRepository
	historyRepo *repositories.HistoryRepository
}

func NewTopupService() *TopupService {

	return &TopupService{
		topupRepo:    repositories.NewTopupRepository(),
		consumerRepo: repositories.NewConsumerRepository(),
		historyRepo:  repositories.NewHistoryRepository(),
	}
}

func (s *TopupService) Topup(
	consumerID int,
	amount float64,
	phoneNumber string,
) (*models.Topup, error) {

	tx, err := config.DB.Begin()

	if err != nil {
		return nil, err
	}

	defer func() {

		if err != nil {
			tx.Rollback()
		}

	}()

	// Get consumer
	consumer, err :=
		s.consumerRepo.GetByID(
			consumerID,
		)

	// validasi phone no
	if err != nil {
		return nil, err
	}

	if phoneNumber != "" &&
	phoneNumber != consumer.PhoneNumber {
	return nil,
		fmt.Errorf("phone number mismatch")
}

	oldBalance := consumer.Balance

	newBalance := oldBalance + amount

	// Update balance
	err =
		s.consumerRepo.UpdateBalance(
			tx,
			consumerID,
			newBalance,
		)

	if err != nil {
		return nil, err
	}

	// Insert topup

	topup :=
		models.Topup{
			ConsumerID: consumerID,
			Amount:     amount,
			Status:     models.TopupSuccess,
		}

	err =
		s.topupRepo.Create(
			tx,
			&topup,
		)

	if err != nil {
		return nil, err
	}

	// Insert history

	history :=
		models.TransactionHistory{
			ConsumerID:     consumerID,
			TransactionID:  nil,
			Type:           models.HistoryCredit,
			Amount:         amount,
			BalanceBefore:  oldBalance,
			BalanceAfter:   newBalance,
		}

	err =
		s.historyRepo.Create(
			tx,
			&history,
		)

	if err != nil {
		return nil, err
	}

	err = tx.Commit()

	if err != nil {
		return nil, err
	}

	return &topup, nil
}