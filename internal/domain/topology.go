package domain

type ExchangeDeclare struct {
	Name string
	Type string
}

type RetryQueue struct {
	Name string
	TTL  int
}

type TrxQueue struct {
	Queue      string
	RoutingKey string
}

type ConsumerQueue struct {
	Name    string
	Pretech int
}
