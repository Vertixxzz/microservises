package usecase

import (
	"context"
	"strings"

	paymentdomain "github.com/ap2/order-service/internal/payment/domain"
	"github.com/google/uuid"
)

type PaymentUseCase struct {
	repo             PaymentRepository
	declineThreshold int64
}

func NewPaymentUseCase(repo PaymentRepository, declineThreshold int64) *PaymentUseCase {
	return &PaymentUseCase{repo: repo, declineThreshold: declineThreshold}
}

type ProcessPaymentInput struct {
	OrderID string
	Amount  int64
}

func (uc *PaymentUseCase) ProcessPayment(ctx context.Context, input ProcessPaymentInput) (*paymentdomain.Payment, error) {
	orderID := strings.TrimSpace(input.OrderID)
	if existing, err := uc.repo.FindByOrderID(ctx, orderID); err == nil {
		return existing, nil
	}

	payment, err := paymentdomain.NewPayment(
		uuid.New().String(),
		orderID,
		uuid.New().String(),
		input.Amount,
	)
	if err != nil {
		return nil, err
	}

	if uc.declineThreshold > 0 && payment.Amount > uc.declineThreshold {
		payment.Decline()
	}

	if err := uc.repo.Save(ctx, payment); err != nil {
		return nil, err
	}
	return payment, nil
}

func (uc *PaymentUseCase) GetPayment(ctx context.Context, id string) (*paymentdomain.Payment, error) {
	return uc.repo.FindByID(ctx, id)
}

func (uc *PaymentUseCase) GetPaymentByOrderID(ctx context.Context, orderID string) (*paymentdomain.Payment, error) {
	return uc.repo.FindByOrderID(ctx, strings.TrimSpace(orderID))
}
