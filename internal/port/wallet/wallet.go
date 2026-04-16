package walletport

import (
	"context"

	"bybit/internal/domain/funds"
)

type Service interface {
	SubmitWithdraw(ctx context.Context, order funds.WithdrawOrder) (string, error)
}
