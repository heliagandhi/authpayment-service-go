package services

import (
	"authpayment-service-go/models"
	"authpayment-service-go/repositories"
	"authpayment-service-go/request"
	"authpayment-service-go/utils"
	"fmt"
	"time"
)

type AuthService struct {
	consumerRepo *repositories.ConsumerRepository
	sessionRepo  *repositories.SessionRepository
}

func NewAuthService() *AuthService {
	return &AuthService{
		consumerRepo: repositories.NewConsumerRepository(),
		sessionRepo:  repositories.NewSessionRepository(),
	}
}

func (s *AuthService) Register(
	req request.RegisterRequest,
) error {

	existing, err :=
		s.consumerRepo.GetByUsername(
			req.Username,
		)

	if err == nil && existing != nil {
		return fmt.Errorf("username already exists")
	}

	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		return err
	}

	consumer := models.Consumer{
		Name:         req.Name,
		Username:     req.Username,
		PasswordHash: hash,
		PhoneNumber:  req.PhoneNumber,
		Balance:      0,
		Status:       models.ConsumerActive,
	}

	return s.consumerRepo.Create(&consumer)
}

func (s *AuthService) Login(
	req request.LoginRequest,
) (string, time.Time, error) {

	consumer, err := s.consumerRepo.GetByUsername(req.Username,)

	if err != nil {
		return "", time.Time{},
			fmt.Errorf(
				"invalid username or password",
			)
	}

	if consumer == nil {
		return "", time.Time{}, fmt.Errorf("invalid username or password")
	}

	if !utils.CheckPassword(req.Password,consumer.PasswordHash,) {
		return "", time.Time{},
			fmt.Errorf(
				"invalid username or password",
			)
	}

	token, expiredAt, err :=
		utils.GenerateJWT(
			consumer.ID,
		)

	if err != nil {
		return "", time.Time{}, err
	}

	session := models.LoginSession{
		ConsumerID: consumer.ID,
		Token:      token,
		ExpiredAt:  expiredAt,
	}

	err = s.sessionRepo.Create(
		&session,
	)

	if err != nil {
		return "", time.Time{}, err
	}

	return token, expiredAt, nil
}

func (s *AuthService) Logout(
	token string,
) error {

	return s.sessionRepo.Revoke(
		token,
	)
}