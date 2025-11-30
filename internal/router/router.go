package router

import (
	"net/http"

	"frappuccino/internal/handler"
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
	mux.HandleFunc("POST /orders/batch-process", order.BatchProcessOrders)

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
	mux.HandleFunc("GET /inventory/getLeftOvers", inventory.GetLeftOvers)

	// Report routes
	mux.HandleFunc("GET /reports/total-sales", report.GetTotalSales)
	mux.HandleFunc("GET /reports/popular-items", report.GetPopularItems)
	mux.HandleFunc("GET /orders/numberOfOrderedItems", report.ListOrderedItems)
	mux.HandleFunc("GET /reports/search", report.Search)
	mux.HandleFunc("GET /reports/orderedItemsByPeriod", report.GetOrderedItemsByPeriod)

	return mux
}
