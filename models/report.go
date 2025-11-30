package models

type PopItem struct {
	Place int    `json:"place"`
	Name  string `json:"menu_item"`
	Quan  int    `json:"sales"`
}

type TotalSales struct {
	Total float64 `json:"total_sales"`
}

type MenuItemSearchResult struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
}

type OrderSearchResult struct {
	ID           string   `json:"id"`
	CustomerName string   `json:"customer_name"`
	Items        []string `json:"items"`
	Total        float64  `json:"total"`
}

type SearchResult struct {
	MenuItems    []MenuItemSearchResult `json:"menu_items"`
	Orders       []OrderSearchResult    `json:"orders"`
	TotalMatches int                    `json:"total_matches"`
}

type PeriodResult struct {
	Period       string           `json:"period"`
	Month        string           `json:"month,omitempty"`
	Year         string           `json:"year,omitempty"`
	OrderedItems []map[string]int `json:"orderedItems"`
}

type LeftOverItem struct {
	Name     string  `json:"name"`
	Quantity float64 `json:"quantity"`
	Price    float64 `json:"price"`
}

type LeftOversResult struct {
	CurrentPage int            `json:"currentPage"`
	HasNextPage bool           `json:"hasNextPage"`
	PageSize    int            `json:"pageSize"`
	TotalPages  int            `json:"totalPages"`
	Data        []LeftOverItem `json:"data"`
}
