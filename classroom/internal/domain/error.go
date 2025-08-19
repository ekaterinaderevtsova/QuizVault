package domain

import (
	"classroom/pkg/logger"
	"context"
	"errors"
	"fmt"
	"runtime"
)

type ErrorType string

const (
	NotFound      ErrorType = "NOT_FOUND"
	InternalError ErrorType = "INTERNAL_ERROR"
	Forbidden     ErrorType = "FORBIDDEN"
	Conflict      ErrorType = "CONFLICT"
	BadRequest    ErrorType = "BAD_REQUEST"
)

type errorWithLogCtx struct {
	next      error
	errorType ErrorType
	ctx       logger.LogCtx
}

func (e *errorWithLogCtx) Error() string {
	return e.next.Error()
}

func GetErrorType(err error) ErrorType {
	var e *errorWithLogCtx
	if errors.As(err, &e) {
		return e.errorType
	}
	return InternalError
}

func WrapError(ctx context.Context, err error, errorType ErrorType) error {
	_, file, line, _ := runtime.Caller(2)

	c := logger.LogCtx{}
	if x, ok := ctx.Value(logger.Key).(logger.LogCtx); ok {
		c = x
	}

	c.Path = fmt.Sprintf("%s:%d", file, line)

	return &errorWithLogCtx{
		next:      err,
		errorType: errorType,
		ctx:       c,
	}
}

func ErrorCtx(ctx context.Context, err error) context.Context {
	var e *errorWithLogCtx
	if errors.As(err, &e) {
		return context.WithValue(ctx, logger.Key, e.ctx)
	}
	return ctx
}
