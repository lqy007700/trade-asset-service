package permission

import (
	"context"

	riskport "bybit/internal/port/risk"
)

type Service struct {
	risk riskport.Service
}

func NewService(risk riskport.Service) *Service {
	return &Service{risk: risk}
}

func (s *Service) CheckTradePermission(ctx context.Context, userID string) error {
	return s.risk.CheckTradePermission(ctx, userID)
}

func (s *Service) CheckWithdrawPermission(ctx context.Context, userID string) error {
	return s.risk.CheckWithdrawPermission(ctx, userID)
}

func (s *Service) CheckTransferPermission(ctx context.Context, userID string) error {
	return s.risk.CheckTransferPermission(ctx, userID)
}
