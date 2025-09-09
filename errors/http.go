package errors

import "net/http"

type HTTPError struct {
	Code    int
	Message string
	Err     error
}

func (e *HTTPError) Error() string {
	return e.Message
}

func (e *HTTPError) Unwrap() error {
	return e.Err
}

func BadRequest(err error, message string) *HTTPError {
	if message == "" {
		message = "Invalid request"
	}
	return &HTTPError{Code: http.StatusBadRequest, Message: message, Err: err}
}

func NotFound(err error, message string) *HTTPError {
	if message == "" {
		message = "Resource not found"
	}
	return &HTTPError{Code: http.StatusNotFound, Message: message, Err: err}
}

func Internal(err error, message string) *HTTPError {
	if message == "" {
		message = "Internal server error"
	}
	return &HTTPError{Code: http.StatusInternalServerError, Message: message, Err: err}
}