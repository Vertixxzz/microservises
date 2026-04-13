package repository

import (
	"context"
	"database/sql"
	"errors"

	paymentdomain "github.com/ap2/order-service/internal/payment/domain"
)

type PostgresPaymentRepository struct {
	db *sql.DB
}

func NewPostgresPaymentRepository(db *sql.DB) *PostgresPaymentRepository {
	return &PostgresPaymentRepository{db: db}
}

func (r *PostgresPaymentRepository) Save(ctx context.Context, payment *paymentdomain.Payment) error {
	const query = `
		INSERT INTO payments (id, order_id, transaction_id, amount, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)`

	_, err := r.db.ExecContext(ctx, query,
		payment.ID,
		payment.OrderID,
		payment.TransactionID,
		payment.Amount,
		payment.Status,
		payment.CreatedAt,
	)
	return err
}

func (r *PostgresPaymentRepository) FindByID(ctx context.Context, id string) (*paymentdomain.Payment, error) {
	const query = `
		SELECT id, order_id, transaction_id, amount, status, created_at
		FROM payments
		WHERE id = $1`

	row := r.db.QueryRowContext(ctx, query, id)

	var p paymentdomain.Payment
	if err := row.Scan(&p.ID, &p.OrderID, &p.TransactionID, &p.Amount, &p.Status, &p.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, paymentdomain.ErrPaymentNotFound
		}
		return nil, err
	}

	return &p, nil
}

func (r *PostgresPaymentRepository) FindByOrderID(ctx context.Context, orderID string) (*paymentdomain.Payment, error) {
	const query = `
		SELECT id, order_id, transaction_id, amount, status, created_at
		FROM payments
		WHERE order_id = $1`

	row := r.db.QueryRowContext(ctx, query, orderID)

	var p paymentdomain.Payment
	if err := row.Scan(&p.ID, &p.OrderID, &p.TransactionID, &p.Amount, &p.Status, &p.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, paymentdomain.ErrPaymentNotFound
		}
		return nil, err
	}

	return &p, nil
}
