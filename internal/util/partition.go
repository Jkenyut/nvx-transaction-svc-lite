package util

import (
	"hash/fnv"
	"quest1/internal/constant"
)

func GetPartition(id string) int {
	h := fnv.New32a()
	h.Write([]byte(id))

	return int(h.Sum32()) % 2
}

func GetRetryQueueName(retryCount int) string {
	switch retryCount {
	case 1:
		return constant.RetryQueue5s
	case 2:
		return constant.RetryQueue15s
	case 3:
		return constant.RetryQueue1m
	case 4:
		return constant.RetryQueue5m
	default:
		return constant.RetryQueue30m
	}
}

func GetTrxQueue(partition int) string {
	switch partition {
	case 0:
		return constant.RouteP0
	case 1:
		return constant.RouteP1
	default:
		return constant.RouteP0
	}
}
