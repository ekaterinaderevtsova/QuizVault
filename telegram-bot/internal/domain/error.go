package domain

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"telegram-bot/pkg/logger"
)

type ErrorType string

const (
	NotFound      ErrorType = "NOT_FOUND"
	InternalError ErrorType = "INTERNAL_ERROR"
	Forbidden     ErrorType = "FORBIDDEN"
	Conflict      ErrorType = "CONFLICT"
	BadRequest    ErrorType = "BAD_REQUEST"
)

type CustomError struct {
	Type ErrorType
	msg  string
}

func (ce *CustomError) Error() string {
	return ce.msg
}

func NewCustomError(errorType ErrorType, msg string) *CustomError {
	return &CustomError{
		Type: errorType,
		msg:  msg,
	}
}

func Wrap(err error, msg string) *CustomError {
	var ce *CustomError
	if errors.As(err, &ce) {
		return &CustomError{
			Type: ce.Type,
			msg:  fmt.Sprintf("%s: %s", msg, ce.msg),
		}
	}
	return NewCustomError(InternalError, fmt.Sprintf("%s: %v", msg, err))
}

//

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

var ErrUserNoUsername = errors.New("user does not have username")
