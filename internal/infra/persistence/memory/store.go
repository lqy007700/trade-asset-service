package memory

import (
	"context"
	"sort"
	"sync"
	"time"

	"bybit/internal/domain/account"
	"bybit/internal/domain/airdrop"
	"bybit/internal/domain/funds"
	"bybit/internal/domain/ledger"
	"bybit/internal/domain/txcoord"
	"bybit/internal/port/repository"
)

type Store struct {
	mu sync.Mutex

	accounts          map[string]account.AssetAccount
	ledgerEntries     []ledger.Entry
	withdrawOrders    map[string]funds.WithdrawOrder
	airdropTasks      map[string]airdrop.Task
	airdropRecipients map[string][]airdrop.Recipient
	idempotency       map[string]txcoord.IdempotencyRecord
}

// NewStore 创建基于内存的仓储实现，便于先把业务主链路跑通。
func NewStore() *Store {
	return &Store{
		accounts:          make(map[string]account.AssetAccount),
		withdrawOrders:    make(map[string]funds.WithdrawOrder),
		airdropTasks:      make(map[string]airdrop.Task),
		airdropRecipients: make(map[string][]airdrop.Recipient),
		idempotency:       make(map[string]txcoord.IdempotencyRecord),
	}
}

func accountMapKey(key account.Key) string {
	return key.UserID + "|" + key.AccountType + "|" + key.Asset
}

func (s *Store) GetAssetAccount(_ context.Context, key account.Key) (*account.AssetAccount, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	acct, ok := s.accounts[accountMapKey(key)]
	if !ok {
		return nil, repository.ErrNotFound
	}
	copy := acct
	return &copy, nil
}

// SaveAssetAccount 会整体覆盖账户快照。
// 第一版使用内存模型，后续替换为数据库事务即可。
func (s *Store) SaveAssetAccount(_ context.Context, acct *account.AssetAccount) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.accounts[accountMapKey(acct.Key())] = *acct
	return nil
}

func (s *Store) ListUserAccounts(_ context.Context, userID string) ([]*account.AssetAccount, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var accounts []*account.AssetAccount
	for _, acct := range s.accounts {
		if acct.UserID != userID {
			continue
		}
		copy := acct
		accounts = append(accounts, &copy)
	}
	sort.Slice(accounts, func(i, j int) bool {
		if accounts[i].AccountType == accounts[j].AccountType {
			return accounts[i].Asset < accounts[j].Asset
		}
		return accounts[i].AccountType < accounts[j].AccountType
	})
	return accounts, nil
}

func (s *Store) AppendLedgerEntries(_ context.Context, entries ...*ledger.Entry) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, entry := range entries {
		if entry == nil {
			continue
		}
		s.ledgerEntries = append(s.ledgerEntries, *entry)
	}
	return nil
}

func (s *Store) ListLedgerEntriesByUser(_ context.Context, userID string) ([]*ledger.Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var entries []*ledger.Entry
	for _, entry := range s.ledgerEntries {
		if entry.UserID != userID {
			continue
		}
		copy := entry
		entries = append(entries, &copy)
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].CreatedAt.Before(entries[j].CreatedAt)
	})
	return entries, nil
}

func (s *Store) GetWithdrawOrder(_ context.Context, withdrawID string) (*funds.WithdrawOrder, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	order, ok := s.withdrawOrders[withdrawID]
	if !ok {
		return nil, repository.ErrNotFound
	}
	copy := order
	return &copy, nil
}

func (s *Store) SaveWithdrawOrder(_ context.Context, order *funds.WithdrawOrder) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.withdrawOrders[order.WithdrawID] = *order
	return nil
}

func (s *Store) GetAirdropTask(_ context.Context, taskID string) (*airdrop.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, ok := s.airdropTasks[taskID]
	if !ok {
		return nil, repository.ErrNotFound
	}
	copy := task
	return &copy, nil
}

func (s *Store) SaveAirdropTask(_ context.Context, task *airdrop.Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.airdropTasks[task.TaskID] = *task
	return nil
}

func (s *Store) SaveAirdropRecipients(_ context.Context, taskID string, recipients []airdrop.Recipient) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	cloned := make([]airdrop.Recipient, len(recipients))
	copy(cloned, recipients)
	s.airdropRecipients[taskID] = cloned
	return nil
}

func (s *Store) ListAirdropRecipients(_ context.Context, taskID string) ([]airdrop.Recipient, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	recipients, ok := s.airdropRecipients[taskID]
	if !ok {
		return nil, repository.ErrNotFound
	}
	cloned := make([]airdrop.Recipient, len(recipients))
	copy(cloned, recipients)
	return cloned, nil
}

func (s *Store) TryStart(_ context.Context, key string, now time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	record, ok := s.idempotency[key]
	if ok && (record.Status == txcoord.RequestStatusLocked || record.Status == txcoord.RequestStatusSucceeded) {
		return false, nil
	}
	s.idempotency[key] = txcoord.IdempotencyRecord{
		Key:       key,
		Status:    txcoord.RequestStatusLocked,
		CreatedAt: now,
		UpdatedAt: now,
	}
	return true, nil
}

// MarkSuccess 标记幂等请求已经成功处理。
func (s *Store) MarkSuccess(_ context.Context, key string, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	record := s.idempotency[key]
	record.Key = key
	record.Status = txcoord.RequestStatusSucceeded
	if record.CreatedAt.IsZero() {
		record.CreatedAt = now
	}
	record.UpdatedAt = now
	s.idempotency[key] = record
	return nil
}

// MarkFailure 标记幂等请求处理失败，便于后续重试。
func (s *Store) MarkFailure(_ context.Context, key string, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	record := s.idempotency[key]
	record.Key = key
	record.Status = txcoord.RequestStatusFailed
	if record.CreatedAt.IsZero() {
		record.CreatedAt = now
	}
	record.UpdatedAt = now
	s.idempotency[key] = record
	return nil
}
