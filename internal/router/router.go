package router

import (
	"hot-coffee/internal/handler"
	"net/http"
)

func Router(menu handler.MenuHandler, inventory handler.InventoryHandler, order handler.OrderHandler, report handler.ReportHandler) http.Handler {
	mux := http.NewServeMux()

	// Orders routes
	mux.HandleFunc("PUT /orders/{id}", order.UpdateOrder)
	mux.HandleFunc("GET /orders", order.GetOrders)
	mux.HandleFunc("GET /orders/{id}", order.GetOrder)
	mux.HandleFunc("POST /orders", order.PostOrder)
	mux.HandleFunc("DELETE /orders/{id}", order.DeleteOrder)
	mux.HandleFunc("POST /orders/{id}/close", order.CloseOrder)

	// Menu routes
	mux.HandleFunc("GET /menu", menu.GetMenu)
	mux.HandleFunc("POST /menu", menu.PostMenuItem)
	mux.HandleFunc("GET /menu/{id}", menu.GetMenuItem)
	mux.HandleFunc("PUT /menu/{id}", menu.UpdateMenuItem)
	mux.HandleFunc("DELETE /menu/{id}", menu.DeleteMenuItem)

	// Inventory routes
	mux.HandleFunc("POST /inventory", inventory.PostInventoryItem)
	mux.HandleFunc("GET /inventory", inventory.GetInventory)
	mux.HandleFunc("GET /inventory/{id}", inventory.GetInventoryItem)
	mux.HandleFunc("PUT /inventory/{id}", inventory.UpdateInventoryItem)
	mux.HandleFunc("DELETE /inventory/{id}", inventory.DeleteInventoryItem)

	// Report routes
	mux.HandleFunc("GET /reports/total-sales", report.GetTotalSales)
	mux.HandleFunc("GET /reports/popular-items", report.GetPopularItems)
	mux.HandleFunc("GET /orders/numberOfOrderedItems?startDate={startDate}&endDate={endDate}", report.ListOrderedItems)
	// mux.HandleFunc("GET /reports/search")
	// mux.HandleFunc("GET /reports/orderedItemsByPeriod?period={day|month}&month={month}")
	// mux.HandleFunc("GET /inventory/getLeftOvers?sortBy={value}&page={page}&pageSize={pageSize}")
	// mux.HandleFunc("POST /orders/batch-process")

	return mux
}
