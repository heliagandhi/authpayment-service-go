package services

import (
	"fmt"
	"time"

	"authpayment-service-go/models"
	"authpayment-service-go/repositories"
	"authpayment-service-go/request"
)

type HistoryService struct {
	historyRepo *repositories.HistoryRepository
	consumerRepo *repositories.ConsumerRepository
}

func NewHistoryService() *HistoryService {

	return &HistoryService{
		historyRepo: repositories.NewHistoryRepository(),
		consumerRepo: repositories.NewConsumerRepository(),
	}
}

func (s *HistoryService) GetHistory(
	consumerID int,
	req request.HistoryRequest,
) ([]models.TransactionHistory, error) {

	// GET CONSUMER

	consumer, err :=
		s.consumerRepo.GetByID(
			consumerID,
		)

	if err != nil {
		return nil, err
	}

	// VALIDASI PHONE

	if consumer.PhoneNumber != req.PhoneNumber {

		return nil,
			fmt.Errorf("Phone Number Mismatch")
	}

	// PARSE DATE

	start, err :=
		time.Parse(
			"2006-01-02",
			req.StartDate,
		)

	if err != nil {

		return nil,
			fmt.Errorf("Invalid start_date Format")
	}

	end, err :=
		time.Parse(
			"2006-01-02",
			req.EndDate,
		)

	if err != nil {

		return nil,
			fmt.Errorf("Invalid end_date Format")
	}

	// VALIDASI RANGE

	if end.Before(start) {

		return nil,
			fmt.Errorf("end_date Before start_date")
	}

	// max 1 month

	if end.Sub(start).Hours() > 24*31 {

		return nil,
			fmt.Errorf("Maximum Range 1 Month")
	}

	// QUERY REPOSITORY

	histories, err :=
		s.historyRepo.GetByConsumer(
			consumerID,
			start,
			end,
		)

	if err != nil {
		return nil, err
	}

	return histories, nil
}