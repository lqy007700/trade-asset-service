package account

import (
	"errors"
	"time"
)

var (
	ErrInvalidAmount         = errors.New("account: invalid amount")
	ErrInsufficientAvailable = errors.New("account: insufficient available balance")
	ErrInsufficientFrozen    = errors.New("account: insufficient frozen balance")
)

type Key struct {
	UserID      string
	AccountType string
	Asset       string
}

// AssetAccount 是资产系统里的最小资金单元。
// 一条记录代表某个用户在某个账户类型下持有的一种资产。
type AssetAccount struct {
	UserID      string    `json:"user_id"`
	AccountType string    `json:"account_type"`
	Asset       string    `json:"asset"`
	Available   int64     `json:"available"`
	Frozen      int64     `json:"frozen"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// NewAssetAccount 创建一个默认余额为 0 的资产账户。
func NewAssetAccount(userID, accountType, asset string, now time.Time) *AssetAccount {
	return &AssetAccount{
		UserID:      userID,
		AccountType: accountType,
		Asset:       asset,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// Key 返回账户在仓储层里的唯一定位键。
func (a *AssetAccount) Key() Key {
	return Key{
		UserID:      a.UserID,
		AccountType: a.AccountType,
		Asset:       a.Asset,
	}
}

// CreditAvailable 给可用余额加钱，常见于充值、划转转入、成交后收款等场景。
func (a *AssetAccount) CreditAvailable(amount int64, now time.Time) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	a.Available += amount
	a.UpdatedAt = now
	return nil
}

// DebitAvailable 扣减可用余额，常见于划转转出或冻结前验资。
func (a *AssetAccount) DebitAvailable(amount int64, now time.Time) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	if a.Available < amount {
		return ErrInsufficientAvailable
	}
	a.Available -= amount
	a.UpdatedAt = now
	return nil
}

// Freeze 把可用余额转到冻结余额，常见于下单和提币申请。
func (a *AssetAccount) Freeze(amount int64, now time.Time) error {
	if err := a.DebitAvailable(amount, now); err != nil {
		return err
	}
	a.Frozen += amount
	a.UpdatedAt = now
	return nil
}

// Release 把冻结余额退回可用余额，常见于撤单和提币驳回。
func (a *AssetAccount) Release(amount int64, now time.Time) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	if a.Frozen < amount {
		return ErrInsufficientFrozen
	}
	a.Frozen -= amount
	a.Available += amount
	a.UpdatedAt = now
	return nil
}

// DebitFrozen 正式扣减冻结余额，表示资金已经消费或出账。
func (a *AssetAccount) DebitFrozen(amount int64, now time.Time) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	if a.Frozen < amount {
		return ErrInsufficientFrozen
	}
	a.Frozen -= amount
	a.UpdatedAt = now
	return nil
}
