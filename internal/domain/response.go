package domain

type Meta struct {
	Success    bool   `json:"success"`     // true for 2xx, false for 4xx/5xx
	Message    string `json:"message"`     // human-readable, lowercase
	StatusCode int    `json:"status_code"` // HTTP status code as int
	RequestID  string `json:"request_id"`  // correlation ID for tracing
}

type Response struct {
	Meta Meta `json:"meta"`           // always present
	Data any  `json:"data,omitempty"` // omitted when nil
}
