package common

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"bybit/internal/app/apperr"
	"bybit/internal/domain/account"
	"bybit/internal/port/repository"
)

type Clock func() time.Time

type requiredField struct {
	name  string
	value string
}

func Field(name, value string) requiredField {
	return requiredField{name: name, value: value}
}

func RequireFields(fields ...requiredField) error {
	for _, item := range fields {
		if strings.TrimSpace(item.value) == "" {
			return Validationf("%s is required", item.name)
		}
	}
	return nil
}

func Validationf(format string, args ...any) error {
	return fmt.Errorf("%w: %s", apperr.ErrValidation, fmt.Sprintf(format, args...))
}

func ValidateMutationRequest(requestID string) error {
	if strings.TrimSpace(requestID) == "" {
		return Validationf("request_id is required")
	}
	return nil
}

func MutationKey(action, requestID string) string {
	return action + ":" + requestID
}

func BeginMutation(ctx context.Context, store repository.IdempotencyRepository, key string, now time.Time) error {
	ok, err := store.TryStart(ctx, key, now)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: %s", apperr.ErrDuplicateRequest, key)
	}
	return nil
}

func FindOrCreateAccount(ctx context.Context, store repository.AccountRepository, key account.Key, now time.Time) (*account.AssetAccount, error) {
	acct, err := store.GetAssetAccount(ctx, key)
	if err == nil {
		return acct, nil
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	return account.NewAssetAccount(key.UserID, key.AccountType, key.Asset, now), nil
}
