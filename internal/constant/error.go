package constant

const (
	ErrSameAccount                     = "cannot transfer to same account"
	ErrAccountSenderNotEligible        = "sender account not eligible"
	ErrAccountReceiverNotFound         = "receiver account not found"
	ErrInsufficientBalance             = "insufficient balance"
	ErrAccountSenderNotFound           = "account sender not found"
	ErrServerBusy                      = "server busy, please try again later"
	ErrTransactionHistoryAlreadyExists = "transaction history already exists"
	ErrAlreadyProcessed                = "transaction already processed"
	InternalError                      = "internal server error"
	ErrStreamingNotSupported           = "streaming not supported"
	ErrAccountNotFound                 = "account not found"
	ErrTransactionNotFound             = "transaction not found"
)
