package funds

import (
	"errors"
	"time"
)

var ErrInvalidStatus = errors.New("funds: invalid status transition")

type WithdrawStatus string

const (
	WithdrawStatusPendingReview WithdrawStatus = "pending_review"
	WithdrawStatusApproved      WithdrawStatus = "approved"
	WithdrawStatusRejected      WithdrawStatus = "rejected"
)

// TransferOrder 表示一次内部账户划转请求。
type TransferOrder struct {
	RequestID       string    `json:"request_id"`
	FromUserID      string    `json:"from_user_id"`
	FromAccountType string    `json:"from_account_type"`
	ToUserID        string    `json:"to_user_id"`
	ToAccountType   string    `json:"to_account_type"`
	Asset           string    `json:"asset"`
	Amount          int64     `json:"amount"`
	Reference       string    `json:"reference"`
	CreatedAt       time.Time `json:"created_at"`
}

// DepositRecord 表示一次充值入账记录。
type DepositRecord struct {
	RequestID   string    `json:"request_id"`
	UserID      string    `json:"user_id"`
	AccountType string    `json:"account_type"`
	Asset       string    `json:"asset"`
	Amount      int64     `json:"amount"`
	TxID        string    `json:"tx_id"`
	CreatedAt   time.Time `json:"created_at"`
}

// WithdrawOrder 表示一笔提币申请及其审核状态。
type WithdrawOrder struct {
	WithdrawID   string         `json:"withdraw_id"`
	RequestID    string         `json:"request_id"`
	UserID       string         `json:"user_id"`
	AccountType  string         `json:"account_type"`
	Asset        string         `json:"asset"`
	Amount       int64          `json:"amount"`
	Address      string         `json:"address"`
	Status       WithdrawStatus `json:"status"`
	ExternalRef  string         `json:"external_ref,omitempty"`
	RejectReason string         `json:"reject_reason,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

// NewWithdrawOrder 创建新的提币申请，初始状态为待审核。
func NewWithdrawOrder(withdrawID, requestID, userID, accountType, asset string, amount int64, address string, now time.Time) *WithdrawOrder {
	return &WithdrawOrder{
		WithdrawID:  withdrawID,
		RequestID:   requestID,
		UserID:      userID,
		AccountType: accountType,
		Asset:       asset,
		Amount:      amount,
		Address:     address,
		Status:      WithdrawStatusPendingReview,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// Approve 表示提币审核通过，后续可交给钱包系统继续处理链上出账。
func (w *WithdrawOrder) Approve(externalRef string, now time.Time) error {
	if w.Status != WithdrawStatusPendingReview {
		return ErrInvalidStatus
	}
	w.Status = WithdrawStatusApproved
	w.ExternalRef = externalRef
	w.UpdatedAt = now
	return nil
}

// Reject 表示提币审核拒绝，资产侧需要把冻结金额退回可用余额。
func (w *WithdrawOrder) Reject(reason string, now time.Time) error {
	if w.Status != WithdrawStatusPendingReview {
		return ErrInvalidStatus
	}
	w.Status = WithdrawStatusRejected
	w.RejectReason = reason
	w.UpdatedAt = now
	return nil
}
