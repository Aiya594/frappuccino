package handler

import (
	"log/slog"
	"net/http"

	"hot-coffee/internal/service"
	"hot-coffee/models"
)

func NewReport(reportSvc service.IReportSvc, logger *slog.Logger) *ReportHandler {
	return &ReportHandler{
		reportSvc: reportSvc,
		logger:    logger,
	}
}

type ReportHandler struct {
	reportSvc service.IReportSvc
	logger    *slog.Logger
}

func (h *ReportHandler) ListOrderedItems(w http.ResponseWriter, r *http.Request) {

	start := r.URL.Query().Get("startDate")
	end := r.URL.Query().Get("endDate")

	ordered_items, err := h.reportSvc.ListOrderedItems(start, end)
	if err != nil {
		h.logger.Error("couldn't create a new order", "operation", "GET /orders/numberOfOrderedItems?startDate={startDate}&endDate={endDate}", "error", err)
		errorResponse := models.Error{Message: "couldn't get list of ordered items" + err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	h.logger.Info("list of ordered item recieved", "operation", "GET /orders/numberOfOrderedItems?startDate={startDate}&endDate={endDate}")
	writeJSON(w, http.StatusOK, ordered_items)
}

func (h *ReportHandler) GetTotalSales(w http.ResponseWriter, r *http.Request) {
	total, err := h.reportSvc.GetTotalSales()
	if err != nil {
		h.logger.Error("couldn't count total sales", "operation", "getTotalSales", "error", err)
		errorResponse := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	h.logger.Info("sum of total sales recieved", "operation", "getTotalSales")
	writeJSON(w, http.StatusOK, models.TotalSales{Total: total})
}

func (h *ReportHandler) GetPopularItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.reportSvc.GetPopularItems()
	if err != nil {
		h.logger.Error("couldn't recieve popular items", "operation", "getPopularItems", "error", err)
		errorResponse := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	h.logger.Info("list of popelar items recieved", "operation", "getPopularItems")
	writeJSON(w, http.StatusOK, items)
}
