package repositories

import (
	"authpayment-service-go/config"
	"authpayment-service-go/models"
)

type LinkageRepository struct{}

func NewLinkageRepository() *LinkageRepository {
	return &LinkageRepository{}
}

// Check existing linkage
func (r *LinkageRepository) GetLinkage(
	consumerID int,
	merchantID int,
) (*models.ConsumerMerchantLinkage, error) {

	query := `
	SELECT id,
	       consumer_id,
	       merchant_id,
	       status,
	       linked_at,
	       unlinked_at
	FROM consumer_merchant_linkage
	WHERE consumer_id = $1
	AND merchant_id = $2
	`

	row := config.DB.QueryRow(
		query,
		consumerID,
		merchantID,
	)

	var l models.ConsumerMerchantLinkage

	err := row.Scan(
		&l.ID,
		&l.ConsumerID,
		&l.MerchantID,
		&l.Status,
		&l.LinkedAt,
		&l.UnlinkedAt,
	)

	if err != nil {
		return nil, err
	}

	return &l, nil
}

// Create linkage
func (r *LinkageRepository) Create(
	linkage *models.ConsumerMerchantLinkage,
) error {

	query := `
	INSERT INTO consumer_merchant_linkage
	(consumer_id, merchant_id, status)
	VALUES ($1,$2,$3)
	RETURNING id
	`

	return config.DB.QueryRow(
		query,
		linkage.ConsumerID,
		linkage.MerchantID,
		linkage.Status,
	).Scan(&linkage.ID)
}