package repositories

import (
	"authpayment-service-go/config"
	"authpayment-service-go/models"
	"database/sql"
	"time"
)

type HistoryRepository struct{}

func NewHistoryRepository() *HistoryRepository {
	return &HistoryRepository{}
}

func (r *HistoryRepository) Create(
	txRepo Executor,
	history *models.TransactionHistory,
) error {

	query := `
	INSERT INTO transaction_histories
	(consumer_id,
	 transaction_id,
	 type,
	 amount,
	 balance_before,
	 balance_after)
	VALUES ($1,$2,$3,$4,$5,$6)
	`

	_, err := txRepo.Exec(
		query,
		history.ConsumerID,
		history.TransactionID,
		history.Type,
		history.Amount,
		history.BalanceBefore,
		history.BalanceAfter,
	)

	return err
}

func (r *HistoryRepository) GetByConsumer(
	consumerID int,
	startDate time.Time,
	endDate time.Time,
) ([]models.TransactionHistory, error) {

	query := `
	SELECT
	    COALESCE(t.reference_no, 'TOPUP'),
	    h.type,
	    h.amount,
	    h.created_at
	FROM transaction_histories h
	LEFT JOIN transactions t
	    ON h.transaction_id = t.id
	WHERE h.consumer_id = $1
	AND h.created_at BETWEEN $2 AND $3
	ORDER BY h.created_at DESC
	`

	rows, err := config.DB.Query(
		query,
		consumerID,
		startDate,
		endDate,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var histories []models.TransactionHistory

	for rows.Next() {

		var h models.TransactionHistory

		err := rows.Scan(
			&h.ReferenceNo,
			&h.Type,
			&h.Amount,
			&h.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		histories = append(histories, h)
	}

	return histories, nil
}

// history insert
func (r *HistoryRepository) CreateTx(
	tx *sql.Tx,
	history *models.TransactionHistory,
) error {

	query := `
	INSERT INTO transaction_histories
	(consumer_id,
	 transaction_id,
	 type,
	 amount,
	 balance_before,
	 balance_after)
	VALUES ($1,$2,$3,$4,$5,$6)
	`

	_, err := tx.Exec(
		query,
		history.ConsumerID,
		history.TransactionID,
		history.Type,
		history.Amount,
		history.BalanceBefore,
		history.BalanceAfter,
	)

	return err
}