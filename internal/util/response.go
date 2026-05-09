package util

import (
	"context"
	"quest1/internal/constant"
	"quest1/internal/domain"

	"github.com/google/uuid"
)

const (
	RequestID = iota
)

func NewMeta(ctx context.Context, success bool, message string, status int) domain.Meta {

	reqID, _ := GetRequestID(ctx)

	if reqID == "" {
		reqID = V7()
	}

	return domain.Meta{
		Success:    success, // Success status
		Message:    message, // Message string
		StatusCode: status,  // HTTP status code
		RequestID:  reqID,   // Tracing ID
	}
}

func OK(ctx context.Context, message string, data any) domain.Response {
	return domain.Response{Meta: NewMeta(ctx, true, message, 200), Data: data}
}

func Created(ctx context.Context, message string, data any) domain.Response {
	return domain.Response{Meta: NewMeta(ctx, true, message, 201), Data: data}
}

func Accepted(ctx context.Context, message string, data any) domain.Response {
	return domain.Response{Meta: NewMeta(ctx, true, message, 202), Data: data}
}

func BadRequest(ctx context.Context, message string) domain.Response {
	return domain.Response{Meta: NewMeta(ctx, false, message, 400)}
}

func InternalError(ctx context.Context) domain.Response {
	return domain.Response{Meta: NewMeta(ctx, false, constant.InternalError, 500)}
}

func ServerBusy(ctx context.Context) domain.Response {
	return domain.Response{Meta: NewMeta(ctx, false, constant.ErrServerBusy, 503)}
}
func NotSupportStreaming(ctx context.Context) domain.Response {
	return domain.Response{Meta: NewMeta(ctx, false, constant.ErrStreamingNotSupported, 500)}
}
func NotFound(ctx context.Context, message string) domain.Response {
	return domain.Response{Meta: NewMeta(ctx, false, message, 404)}
}

func GetRequestID(ctx context.Context) (string, bool) {
	requestID, ok := ctx.Value(RequestID).(string)
	return requestID, ok
}

func V7() string {
	// new Version 7 UUID
	u, _ := uuid.NewV7()
	return u.String()
}
