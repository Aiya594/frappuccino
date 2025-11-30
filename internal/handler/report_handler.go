package handler

import (
	"log/slog"
	"net/http"
	"strconv"

	"frappuccino/internal/service"
	"frappuccino/models"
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
		h.logger.Error("couldn't get list of ordered items", "operation", "GET /orders/numberOfOrderedItems", "error", err)
		errorResponse := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	h.logger.Info("list of ordered item recieved", "operation", "GET /orders/numberOfOrderedItems")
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

func (h *ReportHandler) Search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	filter := r.URL.Query().Get("filter")
	minPriceStr := r.URL.Query().Get("minPrice")
	maxPriceStr := r.URL.Query().Get("maxPrice")

	var minPrice, maxPrice *float64

	if minPriceStr != "" {
		val, err := strconv.ParseFloat(minPriceStr, 64)
		if err != nil {
			h.logger.Error("invalid minPrice parameter", "operation", "search", "error", err)
			errorResponse := models.Error{Message: "invalid minPrice: " + err.Error()}
			writeJSON(w, http.StatusBadRequest, errorResponse)
			return
		}
		minPrice = &val
	}

	if maxPriceStr != "" {
		val, err := strconv.ParseFloat(maxPriceStr, 64)
		if err != nil {
			h.logger.Error("invalid maxPrice parameter", "operation", "search", "error", err)
			errorResponse := models.Error{Message: "invalid maxPrice: " + err.Error()}
			writeJSON(w, http.StatusBadRequest, errorResponse)
			return
		}
		maxPrice = &val
	}

	result, err := h.reportSvc.Search(query, filter, minPrice, maxPrice)
	if err != nil {
		h.logger.Error("search failed", "operation", "search", "error", err)
		errorResponse := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	h.logger.Info("search completed", "operation", "search", "matches", result.TotalMatches)
	writeJSON(w, http.StatusOK, result)
}

func (h *ReportHandler) GetOrderedItemsByPeriod(w http.ResponseWriter, r *http.Request) {
	period := r.URL.Query().Get("period")
	month := r.URL.Query().Get("month")
	year := r.URL.Query().Get("year")

	result, err := h.reportSvc.GetOrderedItemsByPeriod(period, month, year)
	if err != nil {
		h.logger.Error("failed to get ordered items by period", "operation", "getOrderedItemsByPeriod", "error", err)
		errorResponse := models.Error{Message: err.Error()}
		writeJSON(w, getCode(err), errorResponse)
		return
	}

	h.logger.Info("ordered items by period retrieved", "operation", "getOrderedItemsByPeriod")
	writeJSON(w, http.StatusOK, result)
}
