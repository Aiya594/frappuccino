package handler

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"frappuccino/internal/service"
	"frappuccino/models"
)

func NewMenu(menuSvc service.MenuService, logger *slog.Logger) *MenuHandler {
	return &MenuHandler{
		menuSvc: menuSvc,
		logger:  logger,
	}
}

type MenuHandler struct {
	menuSvc service.MenuService
	logger  *slog.Logger
}

func (h *MenuHandler) GetMenu(w http.ResponseWriter, r *http.Request) {
	items, err := h.menuSvc.GetMenu()
	if err != nil {
		h.logger.Error("failed to get menu", "operation", "getMenu", "error", err)
		response := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), response)
		return
	}
	h.logger.Info("menu retrieved", "operation", "getMenu")
	writeJSON(w, http.StatusOK, items)
}

func (h *MenuHandler) PostMenuItem(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error("couldn't read the request body ", "operation", "postMenuItem", "error", err)
		response := models.Error{Message: "couldn't read the request body " + err.Error()}
		writeJSON(w, getCode(err), response)
		return
	}

	var item models.MenuItem
	err = json.Unmarshal(data, &item)
	if err != nil {
		h.logger.Error("couldn't unmarshal data", "operation", "postMenuItem", "error", err)
		response := models.Error{Message: "couldn't unmarshal data" + err.Error()}
		writeJSON(w, getCode(err), response)
		return
	}

	newItem, err := h.menuSvc.PostMenuItem(item)
	if err != nil {
		h.logger.Error("couldn't post new menu item", "operation", "postMenuItem", "error", err)
		response := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), response)
		return
	}
	h.logger.Info("new menu item posted", "operation", "postMenuItem")

	writeJSON(w, http.StatusCreated, newItem)
}

func (h *MenuHandler) DeleteMenuItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	err := h.menuSvc.DeleteMenuItem(id)
	if err != nil {
		h.logger.Error("couldn't delete menu item", "operation", "postMenuItem", "error", err)
		response := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), response)
		return
	}
	h.logger.Info("menu item deleted", "operation", "deleteMenuItem")
	w.WriteHeader(http.StatusOK)
}

func (h *MenuHandler) GetMenuItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	item, err := h.menuSvc.GetMenuItem(id)
	if err != nil {
		h.logger.Error("couldn't get menu item", "operation", "getMenuItem", "error", err)
		response := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), response)
		return
	}
	h.logger.Info("menu item recieved", "operation", "getMenuItem")
	writeJSON(w, http.StatusOK, item)
}

func (h *MenuHandler) UpdateMenuItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error("couldn't update menu item", "operation", "updateMenuItem", "error", err)
		response := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), response)
		return
	}

	var item models.MenuItem

	if err = json.Unmarshal(data, &item); err != nil {
		h.logger.Error("couldn't update menu item", "operation", "updateMenuItem", "error", err)
		response := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), response)
		return
	}

	newItem, err := h.menuSvc.UpdateMenuItem(id, item)
	if err != nil {
		h.logger.Error("couldn't update menu item", "operation", "updateMenuItem", "error", err)
		response := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), response)
		return
	}

	h.logger.Info("updated menu item", "operation", "updateMenuItem")
	writeJSON(w, http.StatusOK, newItem)
}
