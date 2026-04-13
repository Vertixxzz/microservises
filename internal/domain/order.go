package domain

import (
	"errors"
	"time"
)

const (
	StatusPending   = "Pending"
	StatusPaid      = "Paid"
	StatusFailed    = "Failed"
	StatusCancelled = "Cancelled"
)

var (
	ErrOrderNotFound             = errors.New("order not found")
	ErrInvalidAmount             = errors.New("amount must be greater than 0")
	ErrCustomerIDRequired        = errors.New("customer_id is required")
	ErrItemNameRequired          = errors.New("item_name is required")
	ErrCannotCancelPaid          = errors.New("paid orders cannot be cancelled")
	ErrCannotCancel              = errors.New("only pending orders can be cancelled")
	ErrPaymentDeclined           = errors.New("payment declined")
	ErrPaymentServiceUnavailable = errors.New("payment service unavailable")
)

type Order struct {
	ID         string
	CustomerID string
	ItemName   string
	Amount     int64
	Status     string
	CreatedAt  time.Time
}

func NewOrder(id, customerID, itemName string, amount int64) (*Order, error) {
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}
	if customerID == "" {
		return nil, ErrCustomerIDRequired
	}
	if itemName == "" {
		return nil, ErrItemNameRequired
	}
	return &Order{
		ID:         id,
		CustomerID: customerID,
		ItemName:   itemName,
		Amount:     amount,
		Status:     StatusPending,
		CreatedAt:  time.Now().UTC(),
	}, nil
}

func (o *Order) Cancel() error {
	if o.Status == StatusPaid {
		return ErrCannotCancelPaid
	}
	if o.Status != StatusPending {
		return ErrCannotCancel
	}
	o.Status = StatusCancelled
	return nil
}

func (o *Order) MarkPaid() {
	o.Status = StatusPaid
}

func (o *Order) MarkFailed() {
	o.Status = StatusFailed
}
