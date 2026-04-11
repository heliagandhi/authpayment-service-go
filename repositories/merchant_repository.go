package repositories

import (
	"authpayment-service-go/config"
	"authpayment-service-go/models"
)

type MerchantRepository struct{}

func NewMerchantRepository() *MerchantRepository {
	return &MerchantRepository{}
}

func (r *MerchantRepository) Create(
	merchant *models.Merchant,
) error {

	query := `
	INSERT INTO merchant
	(name, merchant_code, status)
	VALUES ($1,$2,$3)
	RETURNING id
	`

	return config.DB.QueryRow(
		query,
		merchant.Name,
		merchant.MerchantCode,
		merchant.Status,
	).Scan(&merchant.ID)
}

func (r *MerchantRepository) GetAll() (
	[]models.Merchant,
	error,
) {

	query := `
	SELECT id, name, merchant_code,
	       status, created_at, updated_at
	FROM merchant
	ORDER BY id DESC
	`

	rows, err := config.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var merchants []models.Merchant

	for rows.Next() {

		var m models.Merchant

		err := rows.Scan(
			&m.ID,
			&m.Name,
			&m.MerchantCode,
			&m.Status,
			&m.CreatedAt,
			&m.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		merchants = append(
			merchants,
			m,
		)
	}

	return merchants, nil
}

func (r *MerchantRepository) GetByCode(
	code string,
) (*models.Merchant, error) {

	query := `
	SELECT id, name,
	       merchant_code, status
	FROM merchant
	WHERE merchant_code = $1
	`

	row := config.DB.QueryRow(
		query,
		code,
	)

	var m models.Merchant

	err := row.Scan(
		&m.ID,
		&m.Name,
		&m.MerchantCode,
		&m.Status,
	)

	if err != nil {
		return nil, err
	}

	return &m, nil
}

func (r *MerchantRepository) Suspend(
	id int,
) error {

	query := `
	UPDATE merchant
	SET status = $1,
	    updated_at = NOW()
	WHERE id = $2
	`

	_, err := config.DB.Exec(
		query,
		models.MerchantSuspended,
		id,
	)

	return err
}