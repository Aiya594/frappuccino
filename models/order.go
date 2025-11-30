package models

type Order struct {
	ID           string      `json:"order_id"`
	CustomerName string      `json:"customer_name"`
	Items        []OrderItem `json:"items"`
	Status       string      `json:"status"`
	CreatedAt    string      `json:"created_at"`
}

type OrderItem struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
	// Price     float64 `json:"price"` //????
}

type BatchOrderItem struct {
	MenuItemID string `json:"menu_item_id"`
	Quantity   int    `json:"quantity"`
}

type BatchOrderRequest struct {
	CustomerName string           `json:"customer_name"`
	Items        []BatchOrderItem `json:"items"`
}

type BatchOrdersRequest struct {
	Orders []BatchOrderRequest `json:"orders"`
}

type ProcessedOrder struct {
	OrderID      string  `json:"order_id,omitempty"`
	CustomerName string  `json:"customer_name"`
	Status       string  `json:"status"`
	Total        float64 `json:"total,omitempty"`
	Reason       string  `json:"reason,omitempty"`
}

type InventoryUpdate struct {
	IngredientID  string  `json:"ingredient_id"`
	Name          string  `json:"name"`
	QuantityUsed  float64 `json:"quantity_used"`
	Remaining     float64 `json:"remaining"`
}

type BatchSummary struct {
	TotalOrders      int               `json:"total_orders"`
	Accepted         int               `json:"accepted"`
	Rejected         int               `json:"rejected"`
	TotalRevenue     float64           `json:"total_revenue"`
	InventoryUpdates []InventoryUpdate `json:"inventory_updates"`
}

type BatchProcessResult struct {
	ProcessedOrders []ProcessedOrder `json:"processed_orders"`
	Summary         BatchSummary     `json:"summary"`
}