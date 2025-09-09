package errors

import "errors"

var (
	ErrDuplicate = errors.New("subscription already exists")
	ErrNotFound  = errors.New("subscription not found")
	ErrInvalidEndDate = errors.New("invalid end date")
	ErrInvalidPeriod = errors.New("invalid date period")
)
