package errs

import (
	"errors"
	"log/slog"
)

type Code string

const (
	CodeInvalidRequest   Code = "invalid_request"
	CodeInternalError    Code = "internal_error"
	CodeMethodNotAllowed Code = "method_not_allowed"
	CodePathNotFound     Code = "route_not_found"
)

type Error struct {
	message string
	code    Code
	cause   error
}

func (e *Error) Error() string {
	switch {
	case e.message == "":
		if e.cause == nil {
			return ""
		}
		return e.cause.Error()
	case e.cause == nil:
		return e.message
	default:
		return e.message + ": " + e.cause.Error()
	}
}

func (e *Error) Unwrap() error {
	return e.cause
}

func (e *Error) Message() *string {
	if e.message == "" {
		return nil
	}

	return &e.message
}

func (e *Error) Code() Code {
	return e.code
}

func (e *Error) LogValue() slog.Value {
	attrs := []slog.Attr{
		slog.String("message", e.message),
		slog.String("code", string(e.code)),
	}
	if e.cause != nil {
		attrs = append(attrs, slog.Any("cause", e.cause))
	}

	return slog.GroupValue(attrs...)
}

func AsError(err error) (*Error, bool) {
	return errors.AsType[*Error](err)
}

func New(code Code, msg string, cause error) *Error {
	return &Error{
		code:    code,
		message: msg,
		cause:   cause,
	}
}

func NewInternal(cause error) *Error {
	return &Error{
		message: "Internal server error",
		code:    CodeInternalError,
		cause:   cause,
	}
}

func NewValidation() *Error {
	return &Error{
		message: "Request validation failed",
		code:    CodeInvalidRequest,
	}
}
