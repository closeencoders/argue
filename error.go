package argue

import (
	"errors"
	"fmt"
)

var _ error = (*argErrorHandler)(nil)
var _ error = (*parseError)(nil)
var _ errorHandler = &argErrorHandler{}

type errorHandler interface {
	error
	Unwrap() []error
	add(err error) errorHandler
}

type argErrorHandler struct {
	allErrors []error
}

type parseError struct {
	arg string
	pos int
	msg string
}

func (e *parseError) Error() string {
	return fmt.Sprintf("pos %d: %s: %s", e.pos, e.msg, e.arg)
}

func (e *argErrorHandler) Error() string {
	if err := errors.Join(e.allErrors...); err != nil {
		return err.Error()
	}
	return ""
}

func (e *argErrorHandler) Unwrap() []error {
	return e.allErrors
}

func (e *argErrorHandler) add(err error) errorHandler {
	e.allErrors = append(e.allErrors, err)
	return e
}

func (e *argErrorHandler) collapse() errorHandler {
	if len(e.allErrors) == 0 {
		return nil
	}
	return e
}
