package repositories

import (
	"authpayment-service-go/models"
)

type TopupRepository struct{}

func NewTopupRepository() *TopupRepository {
	return &TopupRepository{}
}

func (r *TopupRepository) Create(
	txRepo Executor,
	topup *models.Topup,
) error {

	query := `
	INSERT INTO topup
	(consumer_id, amount, status)
	VALUES ($1,$2,$3)
	RETURNING id
	`

	return txRepo.QueryRow(
		query,
		topup.ConsumerID,
		topup.Amount,
		topup.Status,
	).Scan(&topup.ID)
}