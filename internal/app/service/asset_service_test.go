package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"bybit/internal/domain/account"
	"bybit/internal/domain/airdrop"
	"bybit/internal/domain/funds"
	"bybit/internal/infra/persistence/memory"
	riskstub "bybit/internal/infra/risk"
	walletstub "bybit/internal/infra/wallet"
)

func newTestService() *AssetService {
	store := memory.NewStore()
	risk := riskstub.NewStaticService()
	wallet := walletstub.NewNoopService()
	svc := NewAssetService(store, risk, wallet)
	svc.SetClock(func() time.Time { return time.Unix(1, 0).UTC() })
	return svc
}

func TestWithdrawLifecycleAndDuplicateProtection(t *testing.T) {
	ctx := context.Background()
	svc := newTestService()

	_, err := svc.CreditDeposit(ctx, DepositInput{
		RequestID:   "dep-2",
		UserID:      "u2",
		AccountType: "funding",
		Asset:       "ETH",
		Amount:      50,
		TxID:        "tx-2",
	})
	if err != nil {
		t.Fatalf("deposit failed: %v", err)
	}

	order, err := svc.ApplyWithdraw(ctx, ApplyWithdrawInput{
		RequestID:   "wd-apply-1",
		WithdrawID:  "wd-1",
		UserID:      "u2",
		AccountType: "funding",
		Asset:       "ETH",
		Amount:      10,
		Address:     "0xabc",
	})
	if err != nil {
		t.Fatalf("apply withdraw failed: %v", err)
	}
	if order.Status != funds.WithdrawStatusPendingReview {
		t.Fatalf("unexpected withdraw status: %s", order.Status)
	}

	_, err = svc.ApproveWithdraw(ctx, ApproveWithdrawInput{
		RequestID:  "wd-approve-1",
		WithdrawID: "wd-1",
	})
	if err != nil {
		t.Fatalf("approve withdraw failed: %v", err)
	}

	_, err = svc.CreditDeposit(ctx, DepositInput{
		RequestID:   "dup-1",
		UserID:      "u2",
		AccountType: "funding",
		Asset:       "ETH",
		Amount:      1,
		TxID:        "tx-dup",
	})
	if err != nil {
		t.Fatalf("initial duplicate test deposit failed: %v", err)
	}
	_, err = svc.CreditDeposit(ctx, DepositInput{
		RequestID:   "dup-1",
		UserID:      "u2",
		AccountType: "funding",
		Asset:       "ETH",
		Amount:      1,
		TxID:        "tx-dup",
	})
	if !errors.Is(err, ErrDuplicateRequest) {
		t.Fatalf("expected duplicate request error, got %v", err)
	}

	balances, err := svc.ListBalances(ctx, "u2")
	if err != nil {
		t.Fatalf("list balances failed: %v", err)
	}
	eth := findBalance(t, balances, "funding", "ETH")
	if eth.Available != 41 || eth.Frozen != 0 {
		t.Fatalf("unexpected eth balance after approve: %+v", eth)
	}
}

func TestAirdropExecution(t *testing.T) {
	ctx := context.Background()
	svc := newTestService()

	task, err := svc.CreateAirdropTask(ctx, CreateAirdropInput{
		RequestID:   "air-1",
		TaskID:      "task-1",
		AccountType: "funding",
		Asset:       "USDT",
		Recipients: []AirdropRecipientInput{
			{UserID: "u10", Amount: 100},
			{UserID: "u11", Amount: 200},
		},
	})
	if err != nil {
		t.Fatalf("create airdrop failed: %v", err)
	}
	if task.TotalRecipients != 2 {
		t.Fatalf("unexpected total recipients: %d", task.TotalRecipients)
	}

	task, err = svc.ExecuteAirdropBatch(ctx, ExecuteAirdropInput{
		RequestID: "air-exec-1",
		TaskID:    "task-1",
	})
	if err != nil {
		t.Fatalf("execute airdrop failed: %v", err)
	}
	if task.Status != airdrop.TaskStatusCompleted {
		t.Fatalf("unexpected task status: %s", task.Status)
	}

	balances, err := svc.ListBalances(ctx, "u11")
	if err != nil {
		t.Fatalf("list balances failed: %v", err)
	}
	usdt := findBalance(t, balances, "funding", "USDT")
	if usdt.Available != 200 {
		t.Fatalf("unexpected airdrop balance: %+v", usdt)
	}
}

func findBalance(t *testing.T, balances []*account.AssetAccount, accountType, asset string) *account.AssetAccount {
	t.Helper()
	for _, item := range balances {
		if item.AccountType == accountType && item.Asset == asset {
			return item
		}
	}
	t.Fatalf("balance not found for %s/%s", accountType, asset)
	return nil
}
