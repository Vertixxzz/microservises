package usecase

import (
	"context"

	"github.com/ap2/order-service/internal/domain"
)

type OrderRepository interface {
	Save(ctx context.Context, order *domain.Order) error
	FindByID(ctx context.Context, id string) (*domain.Order, error)
	Update(ctx context.Context, order *domain.Order) error
}

type PaymentClient interface {
	AuthorizePayment(ctx context.Context, orderID string, amount int64) (transactionID string, err error)
}
