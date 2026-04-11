package repositories

import (
	"authpayment-service-go/config"
	"authpayment-service-go/models"
	"database/sql"
)

type ConsumerRepository struct{}

func NewConsumerRepository() *ConsumerRepository {
	return &ConsumerRepository{}
}

func (r *ConsumerRepository) Create(
	consumer *models.Consumer,
) error {

	query := `
	INSERT INTO consumer
	(name, username, password_hash, phone_number, balance, status)
	VALUES ($1,$2,$3,$4,$5,$6)
	`

	_, err := config.DB.Exec(
		query,
		consumer.Name,
		consumer.Username,
		consumer.PasswordHash,
		consumer.PhoneNumber,
		consumer.Balance,
		consumer.Status,
	)

	return err
}

func (r *ConsumerRepository) GetByUsername(
	username string,
) (*models.Consumer, error) {

	query := `
	SELECT id, name, username, password_hash,
	       phone_number, balance, status
	FROM consumer
	WHERE username = $1
	AND deleted_at IS NULL
	`

	row := config.DB.QueryRow(query, username)

	var c models.Consumer

	err := row.Scan(
		&c.ID,
		&c.Name,
		&c.Username,
		&c.PasswordHash,
		&c.PhoneNumber,
		&c.Balance,
		&c.Status,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &c, nil
}

func (r *ConsumerRepository) UpdateBalance(
	txRepo Executor,
	consumerID int,
	newBalance float64,
) error {

	query := `
	UPDATE consumer
	SET balance = $1,
	    updated_at = NOW()
	WHERE id = $2
	`

	_, err := txRepo.Exec(
		query,
		newBalance,
		consumerID,
	)

	return err
}

func (r *ConsumerRepository) GetByID(
	id int,
) (*models.Consumer, error) {

	query := `
	SELECT id,
	       name,
	       username,
	       password_hash,
	       phone_number,
	       balance,
	       status
	FROM consumer
	WHERE id = $1
	AND deleted_at IS NULL
	`

	row := config.DB.QueryRow(query, id)

	var c models.Consumer

	err := row.Scan(
		&c.ID,
		&c.Name,
		&c.Username,
		&c.PasswordHash,
		&c.PhoneNumber,
		&c.Balance,
		&c.Status,
	)

	if err != nil {
		return nil, err
	}

	return &c, nil
}

func (r *ConsumerRepository) UpdateBalanceTx(
	tx *sql.Tx,
	consumerID int,
	newBalance float64,
) error {

	query := `
	UPDATE consumer
	SET balance = $1,
	    updated_at = CURRENT_TIMESTAMP
	WHERE id = $2
	`

	_, err := tx.Exec(
		query,
		newBalance,
		consumerID,
	)

	return err
}