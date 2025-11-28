package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"hot-coffee/internal/dal"
	"hot-coffee/internal/service"
)

func writeJSON(w http.ResponseWriter, statusCode int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if v != nil {
		data, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			http.Error(w, `{"error":"failed to encode JSON"}`, http.StatusInternalServerError)
			return
		}
		w.Write(data)
	}
}

func getCode(err error) int {
	if err == nil {
		return http.StatusOK
	}

	// 400 Bad Request
	if errors.Is(err, service.ErrEmptyField) ||
		errors.Is(err, service.ErrItemFields) ||
		errors.Is(err, service.ErrInvalidInput) ||
		errors.Is(err, service.ErrItemId) ||
		errors.Is(err, service.ErrItemPrice) ||
		errors.Is(err, service.ErrNegativeValue) ||
		errors.Is(err, service.ErrNegativeOrder) ||
		errors.Is(err, dal.ErrInvalidRequest) ||
		errors.Is(err, service.ErrInvalidDate) {
		return http.StatusBadRequest
	}

	// 404 Not Found
	if errors.Is(err, service.ErrItemNotFound) ||
		errors.Is(err, service.ErrEmptyOrder) ||
		errors.Is(err, dal.ErrOrderNotFound) ||
		errors.Is(err, dal.ErrMenuItemNotFound) ||
		errors.Is(err, dal.ErrIngredientNotFound) {
		return http.StatusNotFound
	}

	// 409 Conflict
	if errors.Is(err, service.ErrDuplicateIngredient) ||
		errors.Is(err, service.ErrDuplicateItem) ||
		errors.Is(err, service.ErrDuplicateOrder) ||
		errors.Is(err, service.ErrAlreadyClosed) ||
		errors.Is(err, service.ErrNotEnough) {
		return http.StatusConflict
	}

	// 500 Internal Server Error
	if errors.Is(err, dal.ErrInternalError) {
		return http.StatusInternalServerError
	}

	return http.StatusInternalServerError
}
