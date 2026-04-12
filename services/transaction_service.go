package services

import (
	"fmt"
	"time"

	"authpayment-service-go/config"
	"authpayment-service-go/models"
	"authpayment-service-go/repositories"
	"authpayment-service-go/request"
)

type TransactionService struct {
	transactionRepo *repositories.TransactionRepository
	merchantRepo    *repositories.MerchantRepository
	consumerRepo *repositories.ConsumerRepository
	historyRepo     *repositories.HistoryRepository
}

func NewTransactionService() *TransactionService {
	return &TransactionService{
		transactionRepo: repositories.NewTransactionRepository(),
		merchantRepo:    repositories.NewMerchantRepository(),
		consumerRepo:    repositories.NewConsumerRepository(),
		historyRepo:     repositories.NewHistoryRepository(),
	}
}

// auth payment transaction
func (s *TransactionService) Create(
	consumerID int,
	req request.CreateTransactionRequest,
) (*models.Transaction, string, error) {

	// STEP 1 — GET CONSUMER

	consumer, err :=
		s.consumerRepo.GetByID(
			consumerID,
		)

	if err != nil {
		return nil, "", err
	}

	// VALIDASI PHONE

	if consumer.PhoneNumber != req.PhoneNumber {

		return nil, "",
			fmt.Errorf("Phone Number Mismatch")
	}

	// STEP 2 — GET MERCHANT

	merchant, err :=
		s.merchantRepo.GetByCode(
			req.MerchantCode,
		)

	if err != nil {

		return nil, "",
			fmt.Errorf("Merchant Not Found")
	}

	// VALIDASI STATUS

	if merchant.Status != models.MerchantActive {

		return nil, "",
			fmt.Errorf("Merchant Suspended")
	}

	// STEP 3 — CREATE TRANSACTION
	// expiredAt := time.Now().Add(15 * time.Minute)
	expiredAt :=
	time.Now().Add(
		time.Duration(
			models.TransactionExpiryMinutes,
		) * time.Minute,
	)
	tx := models.Transaction{
		ReferenceNo: req.ReferenceNo,
		ConsumerID:  consumerID,
		MerchantID:  merchant.ID,
		Amount:      req.Amount,
		Status:      models.TransactionInitiated,

		ExpiredAt: expiredAt,
	}

	err =
		s.transactionRepo.Create(&tx)

	if err != nil {

		return nil, "", err
	}

	return &tx, consumer.PhoneNumber, nil
}

//capture transaction
func (s *TransactionService) Capture(
	req request.CaptureTransactionRequest,
	consumerID int,
) (*models.Transaction, string, error) {

	// BEGIN SQL TX
	dbTx, err :=
		config.DB.Begin()

	if err != nil {
		return nil, "", err
	}

	// ROLLBACK SAFETY
	defer dbTx.Rollback()

	// GET TRANSACTION
	txData, err :=
		s.transactionRepo.GetByReferenceTx(
			dbTx,
			req.ReferenceNo,
		)

	if err != nil {
		return nil, "", err
	}

	// VALIDASI MERCHANT
	merchant, err :=
		s.merchantRepo.GetByCode(
			req.MerchantCode,
		)

	if err != nil {
		return nil, "", fmt.Errorf("Merchant Not Found")
	}

	if merchant.ID != txData.MerchantID {

		return nil, "", fmt.Errorf(
			"Invalid Merchant",
		)
	}

	// VALIDASI CONSUMER
	consumer, err :=
		s.consumerRepo.GetByID(
			consumerID,
		)

	if err != nil {
		return nil, "", err
	}

	// VALIDASI PHONE NO
	if consumer.PhoneNumber != req.PhoneNumber {

		return nil, "", fmt.Errorf(
			"Phone Number Mismatch",
		)
	}

	// VALIDASI OWNER
	if txData.ConsumerID != consumerID {

		return nil, "", fmt.Errorf(
			"Transaction Not Permitted",
		)
	}

	// VALIDASI STATUS
	if txData.Status != models.TransactionInitiated {

		return nil, "", fmt.Errorf(
			"Transaction Not Initiated",
		)
	}

	// VALIDASI EXPIRY
	if time.Now().After(txData.ExpiredAt) {

		return nil, "", fmt.Errorf(
			"Transaction Expired",
		)
	}

	// VALIDASI BALANCE
	if consumer.Balance < txData.Amount {

		return nil, "", fmt.Errorf(
			"Insufficient Balance",
		)
	}

	// CALCULATE BALANCE
	before := consumer.Balance

	after := before - txData.Amount

	// UPDATE BALANCE
	err =
		s.consumerRepo.
			UpdateBalanceTx(
				dbTx,
				consumerID,
				after,
			)

	if err != nil {
		return nil, "", err
	}

	// INSERT HISTORY
	history :=
		models.TransactionHistory{
			ConsumerID:    consumerID,
			TransactionID: &txData.ID,
			Type:          models.HistoryDebit,
			Amount:        txData.Amount,
			BalanceBefore: before,
			BalanceAfter:  after,
		}

	err =
		s.historyRepo.
			CreateTx(
				dbTx,
				&history,
			)

	if err != nil {
		return nil, "", err
	}

	// UPDATE STATUS TRANSACTION
	err =
		s.transactionRepo.
			UpdateStatusTx(
				dbTx,
				txData.ID,
				models.TransactionCaptured,
			)

	if err != nil {
		return nil, "", err
	}

	// SET captured_at
	err =
		s.transactionRepo.
			SetCapturedAtTx(
				dbTx,
				txData.ID,
			)

	if err != nil {
		return nil, "", err
	}

	// RELOAD UPDATED TRANSACTION
	updatedTx, err :=
		s.transactionRepo.GetByReferenceTx(
			dbTx,
			req.ReferenceNo,
		)

	if err != nil {
		return nil, "", err
	}

	// COMMIT
	err = dbTx.Commit()

	if err != nil {
		return nil, "", err
	}

	return updatedTx, consumer.PhoneNumber, nil
}


func (s *TransactionService) Refund(
	req request.RefundTransactionRequest,
	consumerID int,
) (*models.Transaction, string, error) {

	dbTx, err :=
		config.DB.Begin()

	if err != nil {
		return nil, "", err
	}

	defer dbTx.Rollback()

	// GET TRANSACTION

	txData, err :=
		s.transactionRepo.GetByReferenceTx(
			dbTx,
			req.ReferenceNo,
		)

	if err != nil {
		return nil, "", err
	}

	// VALIDASI MERCHANT

	merchant, err :=
		s.merchantRepo.GetByCode(
			req.MerchantCode,
		)

	if err != nil {
		return nil, "", fmt.Errorf("Merchant Not Found")
	}

	if merchant.ID != txData.MerchantID {

		return nil, "", fmt.Errorf(
			"Invalid Merchant",
		)
	}

	// VALIDASI CONSUMER

	consumer, err :=
		s.consumerRepo.GetByID(
			consumerID,
		)

	if err != nil {
		return nil, "", err
	}

	if consumer.PhoneNumber != req.PhoneNumber {

		return nil, "", fmt.Errorf(
			"Phone Number Mismatch",
		)
	}

	// VALIDASI STATUS

	if txData.Status != models.TransactionCaptured &&
		txData.Status != models.TransactionReserveRefund {

		return nil, "", fmt.Errorf(
			"Transaction Not Refundable",
		)
	}

	// VALIDASI REFUND LIMIT

	totalRefund :=
		txData.RefundedAmount + req.Amount

	if totalRefund > txData.Amount {

		return nil, "", fmt.Errorf(
			"Refund Amount Exceeds Transaction Amount",
		)
	}

	// UPDATE BALANCE

	before := consumer.Balance

	after :=
		before + req.Amount

	err =
		s.consumerRepo.
			UpdateBalanceTx(
				dbTx,
				consumerID,
				after,
			)

	if err != nil {
		return nil, "", err
	}

	// INSERT HISTORY (CREDIT)

	history :=
		models.TransactionHistory{
			ConsumerID:    consumerID,
			TransactionID: &txData.ID,
			Type:          models.HistoryCredit,
			Amount:        req.Amount,
			BalanceBefore: before,
			BalanceAfter:  after,
		}

	err =
		s.historyRepo.
			CreateTx(
				dbTx,
				&history,
			)

	if err != nil {
		return nil, "", err
	}

	// DETERMINE STATUS

	var status string

	if totalRefund == txData.Amount {

		status = models.TransactionRefunded

	} else {

		status = models.TransactionReserveRefund
	}

	// UPDATE REFUND

	err =
		s.transactionRepo.
			UpdateRefundTx(
				dbTx,
				txData.ID,
				totalRefund,
				status,
			)

	if err != nil {
		return nil, "", err
	}

	// SET refunded_at

	err =
		s.transactionRepo.
			SetRefundedAtTx(
				dbTx,
				txData.ID,
			)

	if err != nil {
		return nil, "", err
	}

	updatedTx, err :=
		s.transactionRepo.GetByReferenceTx(
			dbTx,
			req.ReferenceNo,
		)

	if err != nil {
		return nil, "", err
	}

	err = dbTx.Commit()

	if err != nil {
		return nil, "", err
	}

	return updatedTx, consumer.PhoneNumber, nil
}

// VOID TRANSACTION

func (s *TransactionService) Void(
	req request.VoidTransactionRequest,
	consumerID int,
) (*models.Transaction, string, error) {

	// BEGIN SQL TX

	dbTx, err :=
		config.DB.Begin()

	if err != nil {
		return nil, "", err
	}

	defer dbTx.Rollback()

	// GET TRANSACTION

	txData, err :=
		s.transactionRepo.GetByReferenceTx(
			dbTx,
			req.ReferenceNo,
		)

	if err != nil {
		return nil, "", err
	}

	// VALIDASI MERCHANT

	merchant, err :=
		s.merchantRepo.GetByCode(
			req.MerchantCode,
		)

	if err != nil {
		return nil, "",
			fmt.Errorf("Merchant Not Found")
	}

	if merchant.ID != txData.MerchantID {

		return nil, "",
			fmt.Errorf("Invalid Merchant")
	}

	// VALIDASI CONSUMER

	consumer, err :=
		s.consumerRepo.GetByID(
			consumerID,
		)

	if err != nil {
		return nil, "", err
	}

	// VALIDASI PHONE

	if consumer.PhoneNumber != req.PhoneNumber {

		return nil, "",
			fmt.Errorf("Phone Number Mismatch")
	}

	// VALIDASI OWNER

	if txData.ConsumerID != consumerID {

		return nil, "",
			fmt.Errorf("Transaction Not Permitted")
	}

	// VALIDASI STATUS

	if txData.Status !=
		models.TransactionInitiated {

		return nil, "",
			fmt.Errorf("Only Initiated Transaction can be Voided")
	}

	// UPDATE STATUS

	err =
		s.transactionRepo.UpdateStatusTx(
			dbTx,
			txData.ID,
			models.TransactionVoid,
		)

	if err != nil {
		return nil, "", err
	}

	// SET VOIDED AT

	err =
		s.transactionRepo.SetVoidedAtTx(
			dbTx,
			txData.ID,
		)

	if err != nil {
		return nil, "", err
	}

	// COMMIT

	err = dbTx.Commit()

	if err != nil {
		return nil, "", err
	}

	// GET UPDATED DATA

	updatedTx, err :=
		s.transactionRepo.GetByReference(
			req.ReferenceNo,
		)

	if err != nil {
		return nil, "", err
	}

	return updatedTx,
		consumer.PhoneNumber,
		nil
}


// inquiry transaction
func (s *TransactionService) Inquiry(
	req request.InquiryTransactionRequest,
	consumerID int,
) (*models.Transaction, string, error) {

	// GET TRANSACTION
	txData, err :=
		s.transactionRepo.GetByReference(
			req.ReferenceNo,
		)

	if err != nil {
		return nil, "", err
	}

	// VALIDASI MERCHANT
	merchant, err :=
		s.merchantRepo.GetByCode(
			req.MerchantCode,
		)

	if err != nil {
		return nil, "", fmt.Errorf(
			"Merchant Not Found",
		)
	}

	if merchant.ID != txData.MerchantID {

		return nil, "", fmt.Errorf(
			"Invalid Merchant",
		)
	}

	// VALIDASI CONSUMER
	consumer, err :=
		s.consumerRepo.GetByID(
			consumerID,
		)

	if err != nil {
		return nil, "", err
	}

	// VALIDASI PHONE
	if consumer.PhoneNumber != req.PhoneNumber {

		return nil, "", fmt.Errorf(
			"Phone Number Mismatch",
		)
	}

	// VALIDASI OWNER
	if txData.ConsumerID != consumerID {

		return nil, "", fmt.Errorf(
			"Transaction Not Permitted",
		)
	}

	return txData,
		consumer.PhoneNumber,
		nil
}