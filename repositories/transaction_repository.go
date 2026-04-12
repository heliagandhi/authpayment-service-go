package repositories

import (
	"authpayment-service-go/config"
	"authpayment-service-go/models"
	"database/sql"
)

type TransactionRepository struct{}

func NewTransactionRepository() *TransactionRepository {
	return &TransactionRepository{}
}

func (r *TransactionRepository) Create(
	tx *models.Transaction,
) error {

	query := `
	INSERT INTO transactions
	(reference_no,
	 consumer_id,
	 merchant_id,
	 amount,
	 status,
	 expired_at)
	VALUES ($1,$2,$3,$4,$5,$6)
	RETURNING id, created_at
	`
	// log.Println("DB CreatedAt in repo:", tx.CreatedAt, "Location:", tx.CreatedAt.Location())
	return config.DB.QueryRow(
		query,
		tx.ReferenceNo,
		tx.ConsumerID,
		tx.MerchantID,
		tx.Amount,
		tx.Status,
		tx.ExpiredAt,
	).Scan(
		&tx.ID,
		&tx.CreatedAt,
	)
}

func (r *TransactionRepository) GetByID(
	id int,
) (*models.Transaction, error) {

	query := `
	SELECT id,
	       reference_no,
	       consumer_id,
	       merchant_id,
	       amount,
	       refunded_amount,
	       status,
	       created_at,
	       expired_at,
       	   captured_at,
		   refunded_at,
		   voided_at
	FROM transactions
	WHERE id = $1
	AND deleted_at IS NULL
	`

	row := config.DB.QueryRow(query, id)

	var tx models.Transaction
	err := row.Scan(
		&tx.ID,
		&tx.ReferenceNo,
		&tx.ConsumerID,
		&tx.MerchantID,
		&tx.Amount,
		&tx.RefundedAmount,
		&tx.Status,
		&tx.CreatedAt,
		&tx.ExpiredAt,
		&tx.CapturedAt,
		&tx.RefundedAt,
		&tx.VoidedAt,
	)

	if err != nil {
		return nil, err
	}

	return &tx, nil
}

func (r *TransactionRepository) UpdateStatusTx(
	dbTx *sql.Tx,
	txID int,
	status string,
) error {

	query := `
	UPDATE transactions
	SET status = $1,
	    updated_at = CURRENT_TIMESTAMP
	WHERE id = $2
	`

	_, err := dbTx.Exec(
		query,
		status,
		txID,
	)

	return err
}

func (r *TransactionRepository) GetByReferenceTx(
	dbTx *sql.Tx,
	ref string,
) (*models.Transaction, error) {

	query := `
	SELECT id,
	       reference_no,
	       consumer_id,
	       merchant_id,
	       amount,
	       refunded_amount,
	       status,
	       created_at,
	       expired_at,
       	   captured_at,
		   refunded_at,
		   voided_at
	FROM transactions
	WHERE reference_no = $1
	AND deleted_at IS NULL
	FOR UPDATE
	`

	row := dbTx.QueryRow(
		query,
		ref,
	)

	var tx models.Transaction
	err := row.Scan(
		&tx.ID,
		&tx.ReferenceNo,
		&tx.ConsumerID,
		&tx.MerchantID,
		&tx.Amount,
		&tx.RefundedAmount,
		&tx.Status,
		&tx.CreatedAt,
		&tx.ExpiredAt,
		&tx.CapturedAt,
		&tx.RefundedAt,
		&tx.VoidedAt,
	)

	if err != nil {
		return nil, err
	}

	return &tx, nil
}

func (r *TransactionRepository) SetCapturedAtTx(
	dbTx *sql.Tx,
	txID int,
) error {

	query := `
	UPDATE transactions
	SET captured_at = CURRENT_TIMESTAMP
	WHERE id = $1
	`

	_, err := dbTx.Exec(
		query,
		txID,
	)

	return err
}

// untuk transaksi refund

func (r *TransactionRepository) UpdateRefundTx(
	dbTx *sql.Tx,
	txID int,
	refundedAmount float64,
	status string,
) error {

	query := `
	UPDATE transactions
	SET refunded_amount = $1,
	    status = $2,
	    updated_at = CURRENT_TIMESTAMP
	WHERE id = $3
	`

	_, err := dbTx.Exec(
		query,
		refundedAmount,
		status,
		txID,
	)

	return err
}

func (r *TransactionRepository) SetRefundedAtTx(
	dbTx *sql.Tx,
	txID int,
) error {

	query := `
	UPDATE transactions
	SET refunded_at = CURRENT_TIMESTAMP
	WHERE id = $1
	`

	_, err := dbTx.Exec(
		query,
		txID,
	)

	return err
}

// untuk transaksi void

func (r *TransactionRepository) SetVoidedAtTx(
	dbTx *sql.Tx,
	txID int,
) error {

	query := `
	UPDATE transactions
	SET voided_at = CURRENT_TIMESTAMP
	WHERE id = $1
	`

	_, err := dbTx.Exec(
		query,
		txID,
	)

	return err
}

func (r *TransactionRepository) GetByReference(
	ref string,
) (*models.Transaction, error) {

	query := `
	SELECT id,
	       reference_no,
	       consumer_id,
	       merchant_id,
	       amount,
	       refunded_amount,
	       status,
	       created_at,
	       expired_at,
	       captured_at,
		   refunded_at,
	       voided_at
	FROM transactions
	WHERE reference_no = $1
	AND deleted_at IS NULL
	`

	row := config.DB.QueryRow(
		query,
		ref,
	)

	var tx models.Transaction

	err := row.Scan(
		&tx.ID,
		&tx.ReferenceNo,
		&tx.ConsumerID,
		&tx.MerchantID,
		&tx.Amount,
		&tx.RefundedAmount,
		&tx.Status,
		&tx.CreatedAt,
		&tx.ExpiredAt,
		&tx.CapturedAt,
		&tx.RefundedAt,
		&tx.VoidedAt,
	)

	if err != nil {
		return nil, err
	}

	return &tx, nil
}