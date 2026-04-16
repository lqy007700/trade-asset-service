package riskstub

import (
	"context"
	"fmt"
	"sync"

	riskport "bybit/internal/port/risk"
)

type StaticService struct {
	mu                  sync.RWMutex
	tradeDeniedUsers    map[string]bool
	withdrawDeniedUsers map[string]bool
	transferDeniedUsers map[string]bool
}

func NewStaticService() *StaticService {
	return &StaticService{
		tradeDeniedUsers:    make(map[string]bool),
		withdrawDeniedUsers: make(map[string]bool),
		transferDeniedUsers: make(map[string]bool),
	}
}

func (s *StaticService) CheckTradePermission(_ context.Context, userID string) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.tradeDeniedUsers[userID] {
		return fmt.Errorf("%w: trade denied for user %s", riskport.ErrPermissionDenied, userID)
	}
	return nil
}

func (s *StaticService) CheckWithdrawPermission(_ context.Context, userID string) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.withdrawDeniedUsers[userID] {
		return fmt.Errorf("%w: withdraw denied for user %s", riskport.ErrPermissionDenied, userID)
	}
	return nil
}

func (s *StaticService) CheckTransferPermission(_ context.Context, userID string) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.transferDeniedUsers[userID] {
		return fmt.Errorf("%w: transfer denied for user %s", riskport.ErrPermissionDenied, userID)
	}
	return nil
}
