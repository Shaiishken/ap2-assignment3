package usecase

import (
	"context"
	"testing"

	"assignment/internal/domain"

	"github.com/stretchr/testify/assert"
)

type MockRepo struct{}

func (m *MockRepo) Create(ctx context.Context, order *domain.Order) error {
	return nil
}

func (m *MockRepo) Update(ctx context.Context, order *domain.Order) error {
	return nil
}

func (m *MockRepo) GetByID(ctx context.Context, id string) (*domain.Order, error) {
	return nil, nil
}

func (m *MockRepo) GetRevenue(ctx context.Context, customerID string) (map[string]interface{}, error) {
	return nil, nil
}

type MockPayment struct{}

func (m *MockPayment) ProcessPayment(ctx context.Context, orderID string, amount int64) (string, error) {
	return "Authorized", nil
}

func TestCreateOrder_InvalidAmount(t *testing.T) {

	repo := &MockRepo{}
	payment := &MockPayment{}

	uc := NewOrderUsecase(repo, payment)

	_, err := uc.CreateOrder(
		context.Background(),
		"1",
		"iPhone",
		-100,
	)

	assert.Error(t, err)
}
