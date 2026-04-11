package repositories

import (
	"authpayment-service-go/config"
	"authpayment-service-go/models"
)

type SessionRepository struct{}

func NewSessionRepository() *SessionRepository {
	return &SessionRepository{}
}

func (r *SessionRepository) Create(
	session *models.LoginSession,
) error {

	query := `
	INSERT INTO login_session
	(consumer_id, token, expired_at)
	VALUES ($1,$2,$3)
	`

	_, err := config.DB.Exec(
		query,
		session.ConsumerID,
		session.Token,
		session.ExpiredAt,
	)

	return err
}

func (r *SessionRepository) GetByToken(
	token string,
) (*models.LoginSession, error) {

	query := `
	SELECT id, consumer_id,
	       expired_at, revoked_at
	FROM login_session
	WHERE token = $1
	`

	row := config.DB.QueryRow(query, token)

	var s models.LoginSession

	err := row.Scan(
		&s.ID,
		&s.ConsumerID,
		&s.ExpiredAt,
		&s.RevokedAt,
	)

	if err != nil {
		return nil, err
	}

	return &s, nil
}

func (r *SessionRepository) Revoke(
	token string,
) error {

	query := `
	UPDATE login_session
	SET revoked_at = NOW()
	WHERE token = $1
	`

	_, err := config.DB.Exec(
		query,
		token,
	)

	return err
}