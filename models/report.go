package models

type PopItem struct {
	Place int    `json:"place"`
	Name  string `json:"menu_item"`
	Quan  int    `json:"sales"`
}

type TotalSales struct {
	Total float64 `json:"total_sales"`
}
