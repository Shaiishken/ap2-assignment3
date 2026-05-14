package repository

import (
	"database/sql"

	"github.com/Shaiishken/payment-service/internal/domain"
)

type PaymentRepository struct {
	db *sql.DB
}

func NewPaymentRepository(db *sql.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) Save(orderID string, amount int64, status string) error {
	_, err := r.db.Exec(
		"INSERT INTO payments (order_id, amount, status) VALUES ($1,$2,$3)",
		orderID,
		amount,
		status,
	)

	return err
}

func (r *PaymentRepository) FindByAmountRange(min, max int64) ([]domain.Payment, error) {

	rows, err := r.db.Query(
		`
		SELECT order_id, amount, status
		FROM payments
		WHERE ($1 = 0 OR amount >= $1)
		AND ($2 = 0 OR amount <= $2)
		`,
		min,
		max,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var result []domain.Payment

	for rows.Next() {

		var p domain.Payment

		err := rows.Scan(
			&p.OrderID,
			&p.Amount,
			&p.Status,
		)

		if err != nil {
			return nil, err
		}

		result = append(result, p)
	}

	return result, nil
}
