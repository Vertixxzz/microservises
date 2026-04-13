package usecase

import (
	"context"

	"github.com/ap2/order-service/internal/domain"
	"github.com/google/uuid"
)

type OrderUseCase struct {
	repo          OrderRepository
	paymentClient PaymentClient
}

func NewOrderUseCase(repo OrderRepository, paymentClient PaymentClient) *OrderUseCase {
	return &OrderUseCase{
		repo:          repo,
		paymentClient: paymentClient,
	}
}

type CreateOrderInput struct {
	CustomerID string
	ItemName   string
	Amount     int64
}

func (uc *OrderUseCase) CreateOrder(ctx context.Context, input CreateOrderInput) (*domain.Order, error) {
	order, err := domain.NewOrder(uuid.New().String(), input.CustomerID, input.ItemName, input.Amount)
	if err != nil {
		return nil, err
	}

	if err := uc.repo.Save(ctx, order); err != nil {
		return nil, err
	}

	_, payErr := uc.paymentClient.AuthorizePayment(ctx, order.ID, order.Amount)
	if payErr != nil {
		order.MarkFailed()
		_ = uc.repo.Update(ctx, order)
		return order, payErr
	}

	order.MarkPaid()
	if err := uc.repo.Update(ctx, order); err != nil {
		return nil, err
	}
	return order, nil
}

func (uc *OrderUseCase) GetOrder(ctx context.Context, id string) (*domain.Order, error) {
	return uc.repo.FindByID(ctx, id)
}

func (uc *OrderUseCase) CancelOrder(ctx context.Context, id string) (*domain.Order, error) {
	order, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := order.Cancel(); err != nil {
		return nil, err
	}

	if err := uc.repo.Update(ctx, order); err != nil {
		return nil, err
	}
	return order, nil
}
