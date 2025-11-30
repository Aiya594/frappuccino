package handler

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"frappuccino/internal/service"
	"frappuccino/models"
)

func NewOrder(orderSvc service.OrderService, logger *slog.Logger) *OrderHandler {
	return &OrderHandler{
		orderSvc: orderSvc,
		logger:   logger,
	}
}

type OrderHandler struct {
	orderSvc service.OrderService
	logger   *slog.Logger
}

func (h *OrderHandler) PostOrder(w http.ResponseWriter, r *http.Request) {
	bytes, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error("couldn't create a new order", "operation", "postOrder", "error", err)
		errorResponse := models.Error{Message: "couldn't read body of request" + err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	var order models.Order

	if err = json.Unmarshal(bytes, &order); err != nil {
		h.logger.Error("couldn't unmarshal input", "operation", "postOrder", "error", err)
		errorResponse := models.Error{Message: "couldn't unmarshal input: " + err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	newOrder, err := h.orderSvc.PostOrder(order)
	if err != nil {
		h.logger.Error("ccouldn't create a new order", "operation", "postOrder", "error", err)
		errorResponse := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	h.logger.Info("created a new order", "operation", "postOrder")
	writeJSON(w, http.StatusOK, newOrder)
}

func (h *OrderHandler) GetOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := h.orderSvc.GetOrders()
	if err != nil {
		h.logger.Error("couldn't get orders", "operation", "getOrders", "error", err)
		errorResponse := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	h.logger.Info("list of orders recieved", "operation", "getOrders")
	writeJSON(w, http.StatusOK, orders)
}

func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	order, err := h.orderSvc.GetOrder(id)
	if err != nil {
		h.logger.Error("couldn't recieve the order", "operation", "getOrder", "error", err)
		errorResponse := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	h.logger.Info("oreder recieved", "operation", "getOrder")
	writeJSON(w, http.StatusOK, order)
}

func (h *OrderHandler) UpdateOrder(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	bytes, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error("couldn't read body of request", "operation", "updateOrder", "error", err)
		errorResponse := models.Error{Message: "couldn't read body of request" + err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	var order models.Order

	if err = json.Unmarshal(bytes, &order); err != nil {
		h.logger.Error("couldn't unmarshal input", "operation", "updateOrder", "error", err)
		errorResponse := models.Error{Message: "couldn't unmarshal input: " + err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	newOrder, err := h.orderSvc.UpdateOrder(id, order)
	if err != nil {
		h.logger.Error("couldn't update order", "operation", "updateOrder", "error", err)
		errorResponse := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}
	h.logger.Info("order updated", "operation", "updateOrder")
	writeJSON(w, http.StatusOK, newOrder)
}

func (h *OrderHandler) DeleteOrder(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := h.orderSvc.DeleteOrder(id)
	if err != nil {
		h.logger.Error("couldn't delete order", "operation", "deleteOrder", "error", err)
		errorResponse := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}
	h.logger.Info("order deleted", "operation", "deleteOrder")
	w.WriteHeader(http.StatusOK)
}

func (h *OrderHandler) CloseOrder(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := h.orderSvc.CloseOrder(id)
	if err != nil {
		h.logger.Error("couldn't close order", "operation", "closeOrder", "error", err)
		errorResponse := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}
	h.logger.Info("order closed", "operation", "closeOrder")
	w.WriteHeader(http.StatusOK)
}

func (h *OrderHandler) BatchProcessOrders(w http.ResponseWriter, r *http.Request) {
	bytes, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error("couldn't read body of request", "operation", "batchProcessOrders", "error", err)
		errorResponse := models.Error{Message: "couldn't read body of request: " + err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	var batchReq models.BatchOrdersRequest
	if err = json.Unmarshal(bytes, &batchReq); err != nil {
		h.logger.Error("couldn't unmarshal input", "operation", "batchProcessOrders", "error", err)
		errorResponse := models.Error{Message: "couldn't unmarshal input: " + err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	result, err := h.orderSvc.BatchProcessOrders(batchReq)
	if err != nil {
		h.logger.Error("couldn't process batch orders", "operation", "batchProcessOrders", "error", err)
		errorResponse := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	h.logger.Info("batch orders processed", "operation", "batchProcessOrders", 
		"total", result.Summary.TotalOrders, 
		"accepted", result.Summary.Accepted, 
		"rejected", result.Summary.Rejected)
	writeJSON(w, http.StatusOK, result)
}