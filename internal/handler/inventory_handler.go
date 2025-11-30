package handler

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"frappuccino/internal/service"
	"frappuccino/models"
)

func NewInventory(inventSvc service.InventoryService, logger *slog.Logger) *InventoryHandler {
	return &InventoryHandler{
		inventSvc: inventSvc,
		logger:    logger,
	}
}

type InventoryHandler struct {
	inventSvc service.InventoryService
	logger    *slog.Logger
}

func (h *InventoryHandler) GetInventory(w http.ResponseWriter, r *http.Request) {
	items, err := h.inventSvc.GetInventory()
	if err != nil {
		h.logger.Error("couldn't get inventory", "operation", "getInventory", "error", err)
		errorResponse := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	h.logger.Error("inventory recieved", "operation", "getInventory")
	writeJSON(w, http.StatusOK, items)
}

func (h *InventoryHandler) PostInventoryItem(w http.ResponseWriter, r *http.Request) {
	bytes, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error("couldn't read body of request", "operation", "postInventoryItem", "error", err)
		errorResponse := models.Error{Message: "couldn't read body of request" + err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	var item models.InventoryItem

	if err = json.Unmarshal(bytes, &item); err != nil {
		h.logger.Error("couldn't unmarshal input", "operation", "postInventoryItem", "error", err)
		errorResponse := models.Error{Message: "couldn't unmarshal input: " + err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	newItem, err := h.inventSvc.PostInventoryItem(item)
	if err != nil {
		h.logger.Error("couldn't post inventory item", "operation", "postInventoryItem", "error", err)
		errorResponse := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	h.logger.Info("posted new inventory item", "operation", "postInventoryItem")
	writeJSON(w, http.StatusCreated, newItem)
}

func (h *InventoryHandler) UpdateInventoryItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	bytes, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error("couldn't read body of request", "operation", "updateInventoryItem", "error", err)
		errorResponse := models.Error{Message: "couldn't read body of request" + err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	var item models.InventoryItem

	if err = json.Unmarshal(bytes, &item); err != nil {
		h.logger.Error("couldn't unmarshal input", "operation", "updateInventoryItem", "error", err)
		errorResponse := models.Error{Message: "couldn't unmarshal input: " + err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	newItem, err := h.inventSvc.UpdateInventoryItem(id, item)
	if err != nil {
		h.logger.Error("couldn't update inventory item", "operation", "updateInventoryItem", "error", err)
		errorResponse := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	h.logger.Info("updated inventory item", "operation", "updateInventoryItem")
	writeJSON(w, http.StatusOK, newItem)
}

func (h *InventoryHandler) DeleteInventoryItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	err := h.inventSvc.DeleteInventoryItem(id)
	if err != nil {
		h.logger.Error("couldn't delete inventory item", "operation", "deleteInventoryItem", "error", err)
		errorResponse := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}
	h.logger.Info("deleted inventory item", "operation", "deleteInventoryItem")
	w.WriteHeader(http.StatusOK)
}

func (h *InventoryHandler) GetInventoryItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	item, err := h.inventSvc.GetInventoryItem(id)
	if err != nil {
		h.logger.Error("couldn't get inventory item", "operation", "getInventoryItem", "error", err)
		errorResponse := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	h.logger.Info("inventory item recieved", "operation", "getInventoryItem")
	writeJSON(w, http.StatusOK, item)
}

func (h *InventoryHandler) GetLeftOvers(w http.ResponseWriter, r *http.Request) {
	sortBy := r.URL.Query().Get("sortBy")
	pageStr := r.URL.Query().Get("page")
	pageSizeStr := r.URL.Query().Get("pageSize")

	page := 1
	pageSize := 10

	if pageStr != "" {
		val, err := strconv.Atoi(pageStr)
		if err != nil {
			h.logger.Error("invalid page parameter", "operation", "getLeftOvers", "error", err)
			errorResponse := models.Error{Message: "invalid page: " + err.Error()}
			writeJSON(w, http.StatusBadRequest, errorResponse)
			return
		}
		page = val
	}

	if pageSizeStr != "" {
		val, err := strconv.Atoi(pageSizeStr)
		if err != nil {
			h.logger.Error("invalid pageSize parameter", "operation", "getLeftOvers", "error", err)
			errorResponse := models.Error{Message: "invalid pageSize: " + err.Error()}
			writeJSON(w, http.StatusBadRequest, errorResponse)
			return
		}
		pageSize = val
	}

	result, err := h.inventSvc.GetLeftOvers(sortBy, page, pageSize)
	if err != nil {
		h.logger.Error("failed to get leftovers", "operation", "getLeftOvers", "error", err)
		errorResponse := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	h.logger.Info("leftovers retrieved", "operation", "getLeftOvers")
	writeJSON(w, http.StatusOK, result)
}
