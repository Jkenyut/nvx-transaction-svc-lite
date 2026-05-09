package domain

type MessageTrx struct {
	Data       CreateTransactionRequest `json:"data"`
	RetryCount int                      `json:"retry_count"`
	FailReason string                   `json:"fail_reason,omitempty"`
	ExternalID string                   `json:"external_id"`
}
