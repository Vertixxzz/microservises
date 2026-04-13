package usecase

import (
	"context"

	paymentdomain "github.com/ap2/order-service/internal/payment/domain"
)

type PaymentRepository interface {
	Save(ctx context.Context, payment *paymentdomain.Payment) error
	FindByID(ctx context.Context, id string) (*paymentdomain.Payment, error)
	FindByOrderID(ctx context.Context, orderID string) (*paymentdomain.Payment, error)
}
