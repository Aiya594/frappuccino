package handler

import (
	"log/slog"
	"net/http"

	"hot-coffee/internal/service"
	"hot-coffee/models"
)

func NewAggregation(aggreationSvc service.AggregationSvc, logger *slog.Logger) *AggregationHandler {
	return &AggregationHandler{
		aggreationSvc: aggreationSvc,
		logger:        logger,
	}
}

type AggregationHandler struct {
	aggreationSvc service.AggregationSvc
	logger        *slog.Logger
}

func (h *AggregationHandler) GetTotalSales(w http.ResponseWriter, r *http.Request) {
	total, err := h.aggreationSvc.GetTotalSales()
	if err != nil {
		h.logger.Error("couldn't count total sales", "operation", "getTotalSales", "error", err)
		errorResponse := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	h.logger.Info("sum of total sales recieved", "operation", "getTotalSales")
	writeJSON(w, http.StatusOK, models.TotalSales{Total: total})
}

func (h *AggregationHandler) GetPopularItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.aggreationSvc.GetPopularItems()
	if err != nil {
		h.logger.Error("couldn't recieve popular items", "operation", "getPopularItems", "error", err)
		errorResponse := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	h.logger.Info("list of popelar items recieved", "operation", "getPopularItems")
	writeJSON(w, http.StatusOK, items)
}
