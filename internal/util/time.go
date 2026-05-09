package util

import (
	"fmt"
	"quest1/internal/constant"

	"time"
)

func StringToDateTimeSecUTC(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, fmt.Errorf("empty datetime")
	}
	return time.ParseInLocation(constant.LayoutDateTimeSec, s, time.UTC)
}
func DateTimeSecToStringUTC(t time.Time) string {
	return t.Format(constant.LayoutDateTimeSec)
}
func NowUTC() time.Time { return time.Now().UTC() }

func Backoff(i int) time.Duration {
	return time.Duration(i*200) * time.Millisecond
}
