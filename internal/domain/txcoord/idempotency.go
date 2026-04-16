package txcoord

import "time"

type RequestStatus string

const (
	RequestStatusLocked    RequestStatus = "locked"
	RequestStatusSucceeded RequestStatus = "succeeded"
	RequestStatusFailed    RequestStatus = "failed"
)

// IdempotencyRecord 用于记录一次幂等请求当前的执行状态。
type IdempotencyRecord struct {
	Key       string        `json:"key"`
	Status    RequestStatus `json:"status"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}
