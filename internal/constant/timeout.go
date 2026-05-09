package constant

import "time"

const (
	TimeoutAPI      = 30 * time.Second
	TimeoutDB       = 15 * time.Second
	TimeoutRabbitMQ = 10 * time.Second
)
