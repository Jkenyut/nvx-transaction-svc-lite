package domain

import (
	"errors"
	"quest1/internal/util/validator"
)

type StreamSnapshotRequest struct {
	AccountID string `json:"account_id"`
	Limit     int    `json:"limit"`
}

func (s *StreamSnapshotRequest) Validate() error {
	if !validator.RequiredString(s.AccountID) {
		return errors.New("account_id is required")
	}

	if s.Limit == 0 {
		s.Limit = 5
	}

	if s.Limit <= 0 {
		return errors.New("limit must be greater than 0")
	}

	if s.Limit > 100 {
		return errors.New("limit must be less than or equal to 100")
	}

	return nil
}

type NotificationSnapshot struct {
	AccountID string              `json:"account_code"`
	Balance   float64             `json:"balance"`
	Entries   []RecentTransaction `json:"entries"`
}

type GetAllAccount struct {
	AccountID string `json:"account_id"`
	Name      string `json:"name"`
	Tier      string `json:"tier"`
	Status    string `json:"status"`
	Currency  string `json:"currency"`
}
