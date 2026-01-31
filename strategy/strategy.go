package strategy

import (
	"context"
	"cloudquantbot/market"
)

type Signal struct {
	Symbol string
	Action string // BUY, SELL, HOLD
	Confidence float64
	Reason string
	Timestamp int64
}

type Strategy interface {
	Execute(ctx context.Context, kline *market.KLine, indicator *market.Indicator) (*Signal, error)
}

type DeepSeekStrategy struct {
	// Will be implemented in Phase 2
}

func (s *DeepSeekStrategy) Execute(ctx context.Context, kline *market.KLine, indicator *market.Indicator) (*Signal, error) {
	return &Signal{
		Action: "HOLD",
	}, nil
}
