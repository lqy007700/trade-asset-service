package service

import (
	"context"
	"time"

	"bybit/internal/app/asset"
	"bybit/internal/app/common"
	"bybit/internal/app/permission"
	"bybit/internal/domain/account"
	"bybit/internal/domain/airdrop"
	"bybit/internal/domain/funds"
	"bybit/internal/domain/ledger"
	"bybit/internal/port/repository"
	riskport "bybit/internal/port/risk"
	walletport "bybit/internal/port/wallet"
)

type Clock func() time.Time

type AssetService struct {
	assetSvc *asset.Service
}

func NewAssetService(store repository.Store, risk riskport.Service, wallet walletport.Service) *AssetService {
	permissionSvc := permission.NewService(risk)
	return &AssetService{
		assetSvc: asset.NewService(store, permissionSvc, wallet),
	}
}

func (s *AssetService) SetClock(clock Clock) {
	if clock == nil {
		return
	}
	s.assetSvc.SetClock(common.Clock(clock))
}

type CreateAccountInput struct {
	RequestID   string `json:"request_id"`
	UserID      string `json:"user_id"`
	AccountType string `json:"account_type"`
	Asset       string `json:"asset"`
}

type DepositInput struct {
	RequestID   string `json:"request_id"`
	UserID      string `json:"user_id"`
	AccountType string `json:"account_type"`
	Asset       string `json:"asset"`
	Amount      int64  `json:"amount"`
	TxID        string `json:"tx_id"`
}

type TransferInput struct {
	RequestID       string `json:"request_id"`
	FromUserID      string `json:"from_user_id"`
	FromAccountType string `json:"from_account_type"`
	ToUserID        string `json:"to_user_id"`
	ToAccountType   string `json:"to_account_type"`
	Asset           string `json:"asset"`
	Amount          int64  `json:"amount"`
	Reference       string `json:"reference"`
}

type ApplyWithdrawInput struct {
	RequestID   string `json:"request_id"`
	WithdrawID  string `json:"withdraw_id"`
	UserID      string `json:"user_id"`
	AccountType string `json:"account_type"`
	Asset       string `json:"asset"`
	Amount      int64  `json:"amount"`
	Address     string `json:"address"`
}

type ApproveWithdrawInput struct {
	RequestID  string `json:"request_id"`
	WithdrawID string `json:"withdraw_id"`
}

type RejectWithdrawInput struct {
	RequestID  string `json:"request_id"`
	WithdrawID string `json:"withdraw_id"`
	Reason     string `json:"reason"`
}

type CreateAirdropInput struct {
	RequestID   string                  `json:"request_id"`
	TaskID      string                  `json:"task_id"`
	AccountType string                  `json:"account_type"`
	Asset       string                  `json:"asset"`
	Recipients  []AirdropRecipientInput `json:"recipients"`
}

type AirdropRecipientInput struct {
	UserID string `json:"user_id"`
	Amount int64  `json:"amount"`
}

type ExecuteAirdropInput struct {
	RequestID string `json:"request_id"`
	TaskID    string `json:"task_id"`
	Limit     int    `json:"limit"`
}

func (s *AssetService) CreateAccount(ctx context.Context, input CreateAccountInput) (*account.AssetAccount, error) {
	return s.assetSvc.CreateAccount(ctx, asset.CreateAccountInput(input))
}

func (s *AssetService) ListBalances(ctx context.Context, userID string) ([]*account.AssetAccount, error) {
	return s.assetSvc.ListBalances(ctx, userID)
}

func (s *AssetService) CreditDeposit(ctx context.Context, input DepositInput) (*account.AssetAccount, error) {
	return s.assetSvc.CreditDeposit(ctx, asset.DepositInput(input))
}

func (s *AssetService) Transfer(ctx context.Context, input TransferInput) error {
	return s.assetSvc.Transfer(ctx, asset.TransferInput(input))
}

func (s *AssetService) ApplyWithdraw(ctx context.Context, input ApplyWithdrawInput) (*funds.WithdrawOrder, error) {
	return s.assetSvc.ApplyWithdraw(ctx, asset.ApplyWithdrawInput(input))
}

func (s *AssetService) ApproveWithdraw(ctx context.Context, input ApproveWithdrawInput) (*funds.WithdrawOrder, error) {
	return s.assetSvc.ApproveWithdraw(ctx, asset.ApproveWithdrawInput(input))
}

func (s *AssetService) RejectWithdraw(ctx context.Context, input RejectWithdrawInput) (*funds.WithdrawOrder, error) {
	return s.assetSvc.RejectWithdraw(ctx, asset.RejectWithdrawInput(input))
}

func (s *AssetService) CreateAirdropTask(ctx context.Context, input CreateAirdropInput) (*airdrop.Task, error) {
	recipients := make([]asset.AirdropRecipientInput, 0, len(input.Recipients))
	for _, item := range input.Recipients {
		recipients = append(recipients, asset.AirdropRecipientInput(item))
	}
	return s.assetSvc.CreateAirdropTask(ctx, asset.CreateAirdropInput{
		RequestID:   input.RequestID,
		TaskID:      input.TaskID,
		AccountType: input.AccountType,
		Asset:       input.Asset,
		Recipients:  recipients,
	})
}

func (s *AssetService) ExecuteAirdropBatch(ctx context.Context, input ExecuteAirdropInput) (*airdrop.Task, error) {
	return s.assetSvc.ExecuteAirdropBatch(ctx, asset.ExecuteAirdropInput(input))
}

func (s *AssetService) ListLedgerEntries(ctx context.Context, userID string) ([]*ledger.Entry, error) {
	return s.assetSvc.ListLedgerEntries(ctx, userID)
}
