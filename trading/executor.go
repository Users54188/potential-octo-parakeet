package trading

import (
	"context"
	"fmt"
)

type Order struct {
	ID        string
	Symbol    string
	Side      string // BUY, SELL
	Price     float64
	Quantity  int
	Amount    float64
	Status    string // PENDING, FILLED, CANCELLED
	Timestamp int64
}

type Executor interface {
	PlaceOrder(ctx context.Context, order *Order) error
	CancelOrder(ctx context.Context, orderID string) error
	GetPosition(ctx context.Context, symbol string) (*Position, error)
}

type Position struct {
	Symbol      string
	Quantity    int
	TotalCost   float64
	CurrentPrice float64
	PnL         float64
}

type MockExecutor struct {
	// Will be implemented in Phase 3
}

func NewMockExecutor() *MockExecutor {
	return &MockExecutor{}
}

func (e *MockExecutor) PlaceOrder(ctx context.Context, order *Order) error {
	order.Status = "FILLED"
	return nil
}

func (e *MockExecutor) CancelOrder(ctx context.Context, orderID string) error {
	return fmt.Errorf("not implemented")
}

func (e *MockExecutor) GetPosition(ctx context.Context, symbol string) (*Position, error) {
	return &Position{}, nil
}
