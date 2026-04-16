package ledger

import "time"

// Entry 是账本中的一条资金变更记录。
// 任何会影响余额的业务动作，都应该留下对应的账本流水。
type Entry struct {
	ID               string    `json:"id"`
	BizID            string    `json:"biz_id"`
	UserID           string    `json:"user_id"`
	AccountType      string    `json:"account_type"`
	Asset            string    `json:"asset"`
	DeltaAvailable   int64     `json:"delta_available"`
	DeltaFrozen      int64     `json:"delta_frozen"`
	BalanceAvailable int64     `json:"balance_available"`
	BalanceFrozen    int64     `json:"balance_frozen"`
	Reason           string    `json:"reason"`
	CreatedAt        time.Time `json:"created_at"`
}
