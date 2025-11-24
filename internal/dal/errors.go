package dal

import (
	"errors"
)

var (
	ErrInternalError      = errors.New("internal error")
	ErrIngredientNotFound = errors.New("ingredient not found")
	ErrInvalidRequest     = errors.New("invalid request")
	ErrMenuItemNotFound   = errors.New("menu item not found")
	ErrOrderNotFound      = errors.New("no such order")
	ErrItemInUse          = errors.New("item in use in other table")
)
