package domain

import (
	"errors"
	"strings"
	"time"
)

const (
	StatusAuthorized = "Authorized"
	StatusDeclined   = "Declined"
)

var (
	ErrOrderIDRequired   = errors.New("order_id is required")
	ErrInvalidAmount     = errors.New("amount must be greater than 0")
	ErrPaymentNotFound   = errors.New("payment not found")
	ErrAlreadyProcessed  = errors.New("payment already processed")
	ErrTransactionIDMiss = errors.New("transaction_id is required")
)

type Payment struct {
	ID            string
	OrderID       string
	TransactionID string
	Amount        int64
	Status        string
	CreatedAt     time.Time
}

func NewPayment(id, orderID, transactionID string, amount int64) (*Payment, error) {
	if strings.TrimSpace(orderID) == "" {
		return nil, ErrOrderIDRequired
	}
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}
	if strings.TrimSpace(transactionID) == "" {
		return nil, ErrTransactionIDMiss
	}

	return &Payment{
		ID:            id,
		OrderID:       orderID,
		TransactionID: transactionID,
		Amount:        amount,
		Status:        StatusAuthorized,
		CreatedAt:     time.Now().UTC(),
	}, nil
}

func (p *Payment) Decline() {
	p.Status = StatusDeclined
}
