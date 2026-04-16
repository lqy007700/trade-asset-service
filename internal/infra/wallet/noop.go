package walletstub

import (
	"context"

	"bybit/internal/domain/funds"
)

type NoopService struct{}

func NewNoopService() *NoopService {
	return &NoopService{}
}

func (s *NoopService) SubmitWithdraw(_ context.Context, order funds.WithdrawOrder) (string, error) {
	return "withdraw:" + order.WithdrawID, nil
}
