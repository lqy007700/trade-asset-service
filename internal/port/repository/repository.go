package repository

import (
	"context"
	"errors"
	"time"

	"bybit/internal/domain/account"
	"bybit/internal/domain/airdrop"
	"bybit/internal/domain/funds"
	"bybit/internal/domain/ledger"
)

var ErrNotFound = errors.New("repository: not found")

type Store interface {
	AccountRepository
	LedgerRepository
	WithdrawRepository
	AirdropRepository
	IdempotencyRepository
}

type AccountRepository interface {
	GetAssetAccount(ctx context.Context, key account.Key) (*account.AssetAccount, error)
	SaveAssetAccount(ctx context.Context, acct *account.AssetAccount) error
	ListUserAccounts(ctx context.Context, userID string) ([]*account.AssetAccount, error)
}

type LedgerRepository interface {
	AppendLedgerEntries(ctx context.Context, entries ...*ledger.Entry) error
	ListLedgerEntriesByUser(ctx context.Context, userID string) ([]*ledger.Entry, error)
}

type WithdrawRepository interface {
	GetWithdrawOrder(ctx context.Context, withdrawID string) (*funds.WithdrawOrder, error)
	SaveWithdrawOrder(ctx context.Context, order *funds.WithdrawOrder) error
}

type AirdropRepository interface {
	GetAirdropTask(ctx context.Context, taskID string) (*airdrop.Task, error)
	SaveAirdropTask(ctx context.Context, task *airdrop.Task) error
	SaveAirdropRecipients(ctx context.Context, taskID string, recipients []airdrop.Recipient) error
	ListAirdropRecipients(ctx context.Context, taskID string) ([]airdrop.Recipient, error)
}

type IdempotencyRepository interface {
	TryStart(ctx context.Context, key string, now time.Time) (bool, error)
	MarkSuccess(ctx context.Context, key string, now time.Time) error
	MarkFailure(ctx context.Context, key string, now time.Time) error
}
