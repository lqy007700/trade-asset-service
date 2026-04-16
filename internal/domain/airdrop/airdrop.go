package airdrop

import (
	"errors"
	"time"
)

var ErrInvalidStatus = errors.New("airdrop: invalid status transition")

type TaskStatus string

const (
	TaskStatusCreated    TaskStatus = "created"
	TaskStatusProcessing TaskStatus = "processing"
	TaskStatusCompleted  TaskStatus = "completed"
)

type RecipientStatus string

const (
	RecipientStatusPending RecipientStatus = "pending"
	RecipientStatusDone    RecipientStatus = "done"
)

// Task 表示一次空投任务的总体状态。
type Task struct {
	TaskID              string     `json:"task_id"`
	RequestID           string     `json:"request_id"`
	AccountType         string     `json:"account_type"`
	Asset               string     `json:"asset"`
	Status              TaskStatus `json:"status"`
	TotalRecipients     int        `json:"total_recipients"`
	ProcessedRecipients int        `json:"processed_recipients"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

// Recipient 表示空投任务中的单个发放对象。
type Recipient struct {
	UserID string          `json:"user_id"`
	Amount int64           `json:"amount"`
	Status RecipientStatus `json:"status"`
}

// NewTask 创建空投任务。
func NewTask(taskID, requestID, accountType, asset string, totalRecipients int, now time.Time) *Task {
	return &Task{
		TaskID:          taskID,
		RequestID:       requestID,
		AccountType:     accountType,
		Asset:           asset,
		Status:          TaskStatusCreated,
		TotalRecipients: totalRecipients,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
}

// Start 把任务推进到执行中状态。
func (t *Task) Start(now time.Time) error {
	if t.Status != TaskStatusCreated && t.Status != TaskStatusProcessing {
		return ErrInvalidStatus
	}
	t.Status = TaskStatusProcessing
	t.UpdatedAt = now
	return nil
}

// MarkProcessed 根据已处理人数推进任务进度。
func (t *Task) MarkProcessed(count int, now time.Time) {
	t.ProcessedRecipients += count
	if t.ProcessedRecipients >= t.TotalRecipients {
		t.ProcessedRecipients = t.TotalRecipients
		t.Status = TaskStatusCompleted
	} else {
		t.Status = TaskStatusProcessing
	}
	t.UpdatedAt = now
}
