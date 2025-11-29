package dal

import (
	"errors"
)

var (
	ErrInternalError    = errors.New("internal error")
	ErrItemNotFound     = errors.New("item not found")
	ErrInvalidRequest   = errors.New("invalid request")
	ErrMenuItemNotFound = errors.New("menu item not found")
	ErrOrderNotFound    = errors.New("no such order")
	ErrItemInUse        = errors.New("item in use in other table")
	ErrDuplicate        = errors.New("dublicate item")
)
