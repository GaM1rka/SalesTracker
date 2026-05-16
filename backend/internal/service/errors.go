package service

import "errors"

var (
	ErrInvalidItem      = errors.New("invalid item")
	ErrInvalidDateRange = errors.New("invalid date range")
	ErrInvalidListQuery = errors.New("invalid list query")
	ErrItemNotFound     = errors.New("item not found")
)
