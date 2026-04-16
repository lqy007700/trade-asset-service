package asset

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"bybit/internal/app/apperr"
	"bybit/internal/app/common"
	"bybit/internal/app/permission"
	"bybit/internal/domain/account"
	"bybit/internal/domain/airdrop"
	"bybit/internal/domain/funds"
	"bybit/internal/domain/ledger"
	"bybit/internal/port/repository"
	walletport "bybit/internal/port/wallet"
)

type Service struct {
	store      repository.Store
	permission *permission.Service
	wallet     walletport.Service
	clock      common.Clock
	ledgerSeed uint64
}

func NewService(store repository.Store, permissionSvc *permission.Service, wallet walletport.Service) *Service {
	return &Service{
		store:      store,
		permission: permissionSvc,
		wallet:     wallet,
		clock:      time.Now,
	}
}

func (s *Service) SetClock(clock common.Clock) {
	if clock != nil {
		s.clock = clock
	}
}

type CreateAccountInput struct {
	RequestID   string
	UserID      string
	AccountType string
	Asset       string
}

type DepositInput struct {
	RequestID   string
	UserID      string
	AccountType string
	Asset       string
	Amount      int64
	TxID        string
}

type TransferInput struct {
	RequestID       string
	FromUserID      string
	FromAccountType string
	ToUserID        string
	ToAccountType   string
	Asset           string
	Amount          int64
	Reference       string
}

type ApplyWithdrawInput struct {
	RequestID   string
	WithdrawID  string
	UserID      string
	AccountType string
	Asset       string
	Amount      int64
	Address     string
}

type ApproveWithdrawInput struct {
	RequestID  string
	WithdrawID string
}

type RejectWithdrawInput struct {
	RequestID  string
	WithdrawID string
	Reason     string
}

type CreateAirdropInput struct {
	RequestID   string
	TaskID      string
	AccountType string
	Asset       string
	Recipients  []AirdropRecipientInput
}

type AirdropRecipientInput struct {
	UserID string
	Amount int64
}

type ExecuteAirdropInput struct {
	RequestID string
	TaskID    string
	Limit     int
}

func (s *Service) CreateAccount(ctx context.Context, input CreateAccountInput) (*account.AssetAccount, error) {
	if err := common.ValidateMutationRequest(input.RequestID); err != nil {
		return nil, err
	}
	if err := common.RequireFields(
		common.Field("user_id", input.UserID),
		common.Field("account_type", input.AccountType),
		common.Field("asset", input.Asset),
	); err != nil {
		return nil, err
	}

	now := s.clock()
	idemKey := common.MutationKey("create-account", input.RequestID)
	if err := common.BeginMutation(ctx, s.store, idemKey, now); err != nil {
		return nil, err
	}

	acct, err := common.FindOrCreateAccount(ctx, s.store, account.Key{
		UserID:      input.UserID,
		AccountType: input.AccountType,
		Asset:       strings.ToUpper(input.Asset),
	}, now)
	if err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := s.store.SaveAssetAccount(ctx, acct); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := s.store.MarkSuccess(ctx, idemKey, now); err != nil {
		return nil, err
	}
	return acct, nil
}

func (s *Service) ListBalances(ctx context.Context, userID string) ([]*account.AssetAccount, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, common.Validationf("user_id is required")
	}
	return s.store.ListUserAccounts(ctx, userID)
}

func (s *Service) CreditDeposit(ctx context.Context, input DepositInput) (*account.AssetAccount, error) {
	if err := common.ValidateMutationRequest(input.RequestID); err != nil {
		return nil, err
	}
	if input.Amount <= 0 {
		return nil, common.Validationf("amount must be positive")
	}
	if err := common.RequireFields(
		common.Field("user_id", input.UserID),
		common.Field("account_type", input.AccountType),
		common.Field("asset", input.Asset),
		common.Field("tx_id", input.TxID),
	); err != nil {
		return nil, err
	}

	now := s.clock()
	idemKey := common.MutationKey("deposit", input.RequestID)
	if err := common.BeginMutation(ctx, s.store, idemKey, now); err != nil {
		return nil, err
	}

	acct, err := common.FindOrCreateAccount(ctx, s.store, account.Key{
		UserID:      input.UserID,
		AccountType: input.AccountType,
		Asset:       strings.ToUpper(input.Asset),
	}, now)
	if err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := acct.CreditAvailable(input.Amount, now); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := s.store.SaveAssetAccount(ctx, acct); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := s.appendLedger(ctx, &ledger.Entry{
		ID:               s.nextLedgerID(),
		BizID:            input.TxID,
		UserID:           acct.UserID,
		AccountType:      acct.AccountType,
		Asset:            acct.Asset,
		DeltaAvailable:   input.Amount,
		DeltaFrozen:      0,
		BalanceAvailable: acct.Available,
		BalanceFrozen:    acct.Frozen,
		Reason:           "deposit_credit",
		CreatedAt:        now,
	}); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := s.store.MarkSuccess(ctx, idemKey, now); err != nil {
		return nil, err
	}
	return acct, nil
}

func (s *Service) Transfer(ctx context.Context, input TransferInput) error {
	if err := common.ValidateMutationRequest(input.RequestID); err != nil {
		return err
	}
	if input.Amount <= 0 {
		return common.Validationf("amount must be positive")
	}
	if err := common.RequireFields(
		common.Field("from_user_id", input.FromUserID),
		common.Field("from_account_type", input.FromAccountType),
		common.Field("to_user_id", input.ToUserID),
		common.Field("to_account_type", input.ToAccountType),
		common.Field("asset", input.Asset),
	); err != nil {
		return err
	}
	if err := s.permission.CheckTransferPermission(ctx, input.FromUserID); err != nil {
		return err
	}

	now := s.clock()
	idemKey := common.MutationKey("transfer", input.RequestID)
	if err := common.BeginMutation(ctx, s.store, idemKey, now); err != nil {
		return err
	}
	assetCode := strings.ToUpper(input.Asset)
	fromAcct, err := common.FindOrCreateAccount(ctx, s.store, account.Key{
		UserID:      input.FromUserID,
		AccountType: input.FromAccountType,
		Asset:       assetCode,
	}, now)
	if err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return err
	}
	toAcct, err := common.FindOrCreateAccount(ctx, s.store, account.Key{
		UserID:      input.ToUserID,
		AccountType: input.ToAccountType,
		Asset:       assetCode,
	}, now)
	if err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return err
	}
	if err := fromAcct.DebitAvailable(input.Amount, now); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return err
	}
	if err := toAcct.CreditAvailable(input.Amount, now); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return err
	}
	if err := s.store.SaveAssetAccount(ctx, fromAcct); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return err
	}
	if err := s.store.SaveAssetAccount(ctx, toAcct); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return err
	}
	bizID := input.Reference
	if bizID == "" {
		bizID = input.RequestID
	}
	if err := s.appendLedger(ctx,
		&ledger.Entry{
			ID:               s.nextLedgerID(),
			BizID:            bizID,
			UserID:           fromAcct.UserID,
			AccountType:      fromAcct.AccountType,
			Asset:            fromAcct.Asset,
			DeltaAvailable:   -input.Amount,
			BalanceAvailable: fromAcct.Available,
			BalanceFrozen:    fromAcct.Frozen,
			Reason:           "transfer_out",
			CreatedAt:        now,
		},
		&ledger.Entry{
			ID:               s.nextLedgerID(),
			BizID:            bizID,
			UserID:           toAcct.UserID,
			AccountType:      toAcct.AccountType,
			Asset:            toAcct.Asset,
			DeltaAvailable:   input.Amount,
			BalanceAvailable: toAcct.Available,
			BalanceFrozen:    toAcct.Frozen,
			Reason:           "transfer_in",
			CreatedAt:        now,
		},
	); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return err
	}
	return s.store.MarkSuccess(ctx, idemKey, now)
}

func (s *Service) ApplyWithdraw(ctx context.Context, input ApplyWithdrawInput) (*funds.WithdrawOrder, error) {
	if err := common.ValidateMutationRequest(input.RequestID); err != nil {
		return nil, err
	}
	if input.Amount <= 0 {
		return nil, common.Validationf("amount must be positive")
	}
	if err := common.RequireFields(
		common.Field("withdraw_id", input.WithdrawID),
		common.Field("user_id", input.UserID),
		common.Field("account_type", input.AccountType),
		common.Field("asset", input.Asset),
		common.Field("address", input.Address),
	); err != nil {
		return nil, err
	}
	if err := s.permission.CheckWithdrawPermission(ctx, input.UserID); err != nil {
		return nil, err
	}

	now := s.clock()
	idemKey := common.MutationKey("apply-withdraw", input.RequestID)
	if err := common.BeginMutation(ctx, s.store, idemKey, now); err != nil {
		return nil, err
	}
	if _, err := s.store.GetWithdrawOrder(ctx, input.WithdrawID); err == nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, fmt.Errorf("%w: withdraw order already exists", apperr.ErrConflict)
	} else if !errors.Is(err, repository.ErrNotFound) {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}

	acct, err := common.FindOrCreateAccount(ctx, s.store, account.Key{
		UserID:      input.UserID,
		AccountType: input.AccountType,
		Asset:       strings.ToUpper(input.Asset),
	}, now)
	if err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := acct.Freeze(input.Amount, now); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	order := funds.NewWithdrawOrder(input.WithdrawID, input.RequestID, input.UserID, input.AccountType, acct.Asset, input.Amount, input.Address, now)
	if err := s.store.SaveAssetAccount(ctx, acct); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := s.store.SaveWithdrawOrder(ctx, order); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := s.appendLedger(ctx, &ledger.Entry{
		ID:               s.nextLedgerID(),
		BizID:            order.WithdrawID,
		UserID:           acct.UserID,
		AccountType:      acct.AccountType,
		Asset:            acct.Asset,
		DeltaAvailable:   -input.Amount,
		DeltaFrozen:      input.Amount,
		BalanceAvailable: acct.Available,
		BalanceFrozen:    acct.Frozen,
		Reason:           "withdraw_apply",
		CreatedAt:        now,
	}); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := s.store.MarkSuccess(ctx, idemKey, now); err != nil {
		return nil, err
	}
	return order, nil
}

func (s *Service) ApproveWithdraw(ctx context.Context, input ApproveWithdrawInput) (*funds.WithdrawOrder, error) {
	if err := common.ValidateMutationRequest(input.RequestID); err != nil {
		return nil, err
	}
	if err := common.RequireFields(common.Field("withdraw_id", input.WithdrawID)); err != nil {
		return nil, err
	}

	now := s.clock()
	idemKey := common.MutationKey("approve-withdraw", input.RequestID)
	if err := common.BeginMutation(ctx, s.store, idemKey, now); err != nil {
		return nil, err
	}
	order, err := s.store.GetWithdrawOrder(ctx, input.WithdrawID)
	if err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	acct, err := common.FindOrCreateAccount(ctx, s.store, account.Key{
		UserID:      order.UserID,
		AccountType: order.AccountType,
		Asset:       order.Asset,
	}, now)
	if err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := acct.DebitFrozen(order.Amount, now); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	externalRef, err := s.wallet.SubmitWithdraw(ctx, *order)
	if err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := order.Approve(externalRef, now); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := s.store.SaveAssetAccount(ctx, acct); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := s.store.SaveWithdrawOrder(ctx, order); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := s.appendLedger(ctx, &ledger.Entry{
		ID:               s.nextLedgerID(),
		BizID:            order.WithdrawID,
		UserID:           acct.UserID,
		AccountType:      acct.AccountType,
		Asset:            acct.Asset,
		DeltaAvailable:   0,
		DeltaFrozen:      -order.Amount,
		BalanceAvailable: acct.Available,
		BalanceFrozen:    acct.Frozen,
		Reason:           "withdraw_approve",
		CreatedAt:        now,
	}); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := s.store.MarkSuccess(ctx, idemKey, now); err != nil {
		return nil, err
	}
	return order, nil
}

func (s *Service) RejectWithdraw(ctx context.Context, input RejectWithdrawInput) (*funds.WithdrawOrder, error) {
	if err := common.ValidateMutationRequest(input.RequestID); err != nil {
		return nil, err
	}
	if err := common.RequireFields(
		common.Field("withdraw_id", input.WithdrawID),
		common.Field("reason", input.Reason),
	); err != nil {
		return nil, err
	}

	now := s.clock()
	idemKey := common.MutationKey("reject-withdraw", input.RequestID)
	if err := common.BeginMutation(ctx, s.store, idemKey, now); err != nil {
		return nil, err
	}
	order, err := s.store.GetWithdrawOrder(ctx, input.WithdrawID)
	if err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	acct, err := common.FindOrCreateAccount(ctx, s.store, account.Key{
		UserID:      order.UserID,
		AccountType: order.AccountType,
		Asset:       order.Asset,
	}, now)
	if err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := acct.Release(order.Amount, now); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := order.Reject(input.Reason, now); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := s.store.SaveAssetAccount(ctx, acct); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := s.store.SaveWithdrawOrder(ctx, order); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := s.appendLedger(ctx, &ledger.Entry{
		ID:               s.nextLedgerID(),
		BizID:            order.WithdrawID,
		UserID:           acct.UserID,
		AccountType:      acct.AccountType,
		Asset:            acct.Asset,
		DeltaAvailable:   order.Amount,
		DeltaFrozen:      -order.Amount,
		BalanceAvailable: acct.Available,
		BalanceFrozen:    acct.Frozen,
		Reason:           "withdraw_reject",
		CreatedAt:        now,
	}); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := s.store.MarkSuccess(ctx, idemKey, now); err != nil {
		return nil, err
	}
	return order, nil
}

func (s *Service) CreateAirdropTask(ctx context.Context, input CreateAirdropInput) (*airdrop.Task, error) {
	if err := common.ValidateMutationRequest(input.RequestID); err != nil {
		return nil, err
	}
	if err := common.RequireFields(
		common.Field("task_id", input.TaskID),
		common.Field("account_type", input.AccountType),
		common.Field("asset", input.Asset),
	); err != nil {
		return nil, err
	}
	if len(input.Recipients) == 0 {
		return nil, common.Validationf("recipients must not be empty")
	}
	recipients := make([]airdrop.Recipient, 0, len(input.Recipients))
	for _, item := range input.Recipients {
		if strings.TrimSpace(item.UserID) == "" {
			return nil, common.Validationf("recipient user_id is required")
		}
		if item.Amount <= 0 {
			return nil, common.Validationf("recipient amount must be positive")
		}
		recipients = append(recipients, airdrop.Recipient{UserID: item.UserID, Amount: item.Amount, Status: airdrop.RecipientStatusPending})
	}

	now := s.clock()
	idemKey := common.MutationKey("create-airdrop", input.RequestID)
	if err := common.BeginMutation(ctx, s.store, idemKey, now); err != nil {
		return nil, err
	}
	if _, err := s.store.GetAirdropTask(ctx, input.TaskID); err == nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, fmt.Errorf("%w: airdrop task already exists", apperr.ErrConflict)
	} else if !errors.Is(err, repository.ErrNotFound) {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	task := airdrop.NewTask(input.TaskID, input.RequestID, input.AccountType, strings.ToUpper(input.Asset), len(recipients), now)
	if err := s.store.SaveAirdropTask(ctx, task); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := s.store.SaveAirdropRecipients(ctx, task.TaskID, recipients); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := s.store.MarkSuccess(ctx, idemKey, now); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *Service) ExecuteAirdropBatch(ctx context.Context, input ExecuteAirdropInput) (*airdrop.Task, error) {
	if err := common.ValidateMutationRequest(input.RequestID); err != nil {
		return nil, err
	}
	if err := common.RequireFields(common.Field("task_id", input.TaskID)); err != nil {
		return nil, err
	}

	now := s.clock()
	idemKey := common.MutationKey("execute-airdrop", input.RequestID)
	if err := common.BeginMutation(ctx, s.store, idemKey, now); err != nil {
		return nil, err
	}
	task, err := s.store.GetAirdropTask(ctx, input.TaskID)
	if err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	recipients, err := s.store.ListAirdropRecipients(ctx, input.TaskID)
	if err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := task.Start(now); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	processed := 0
	for idx := range recipients {
		if recipients[idx].Status == airdrop.RecipientStatusDone {
			continue
		}
		if input.Limit > 0 && processed >= input.Limit {
			break
		}
		acct, err := common.FindOrCreateAccount(ctx, s.store, account.Key{
			UserID:      recipients[idx].UserID,
			AccountType: task.AccountType,
			Asset:       task.Asset,
		}, now)
		if err != nil {
			_ = s.store.MarkFailure(ctx, idemKey, now)
			return nil, err
		}
		if err := acct.CreditAvailable(recipients[idx].Amount, now); err != nil {
			_ = s.store.MarkFailure(ctx, idemKey, now)
			return nil, err
		}
		if err := s.store.SaveAssetAccount(ctx, acct); err != nil {
			_ = s.store.MarkFailure(ctx, idemKey, now)
			return nil, err
		}
		if err := s.appendLedger(ctx, &ledger.Entry{
			ID:               s.nextLedgerID(),
			BizID:            task.TaskID,
			UserID:           acct.UserID,
			AccountType:      acct.AccountType,
			Asset:            acct.Asset,
			DeltaAvailable:   recipients[idx].Amount,
			BalanceAvailable: acct.Available,
			BalanceFrozen:    acct.Frozen,
			Reason:           "airdrop_credit",
			CreatedAt:        now,
		}); err != nil {
			_ = s.store.MarkFailure(ctx, idemKey, now)
			return nil, err
		}
		recipients[idx].Status = airdrop.RecipientStatusDone
		processed++
	}
	task.MarkProcessed(processed, now)
	if err := s.store.SaveAirdropRecipients(ctx, task.TaskID, recipients); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := s.store.SaveAirdropTask(ctx, task); err != nil {
		_ = s.store.MarkFailure(ctx, idemKey, now)
		return nil, err
	}
	if err := s.store.MarkSuccess(ctx, idemKey, now); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *Service) ListLedgerEntries(ctx context.Context, userID string) ([]*ledger.Entry, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, common.Validationf("user_id is required")
	}
	return s.store.ListLedgerEntriesByUser(ctx, userID)
}

func (s *Service) appendLedger(ctx context.Context, entries ...*ledger.Entry) error {
	return s.store.AppendLedgerEntries(ctx, entries...)
}

func (s *Service) nextLedgerID() string {
	seq := atomic.AddUint64(&s.ledgerSeed, 1)
	return fmt.Sprintf("led-%d", seq)
}
