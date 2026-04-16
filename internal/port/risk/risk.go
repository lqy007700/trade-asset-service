package riskport

import (
	"context"
	"errors"
)

var ErrPermissionDenied = errors.New("risk: permission denied")

type Service interface {
	CheckTradePermission(ctx context.Context, userID string) error
	CheckWithdrawPermission(ctx context.Context, userID string) error
	CheckTransferPermission(ctx context.Context, userID string) error
}
