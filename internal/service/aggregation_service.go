package service

import (
	"fmt"
	"sort"

	"hot-coffee/models"
)

type AggregationSvc interface {
	GetTotalSales() (float64, error)
	GetPopularItems() ([]models.PopItem, error)
}

type AggregationSvcImpl struct {
	order OrderService
	menu  MenuService
}

func NewAggregationSvc(order OrderService, menu MenuService) *AggregationSvcImpl {
	return &AggregationSvcImpl{
		order: order,
		menu:  menu,
	}
}

func (s *AggregationSvcImpl) GetTotalSales() (float64, error) {
	var total float64

	menu, err := s.menu.GetMenu()
	if err != nil {
		return total, err
	}

	orders, err := s.order.GetOrders()
	if err != nil {
		return total, err
	}

	itemsOrder := make(map[string]int) // product_id -> quantity from orders
	for _, order := range orders {
		if order.Status == "closed" {
			for _, item := range order.Items {
				if _, exists := itemsOrder[item.ProductID]; exists {
					itemsOrder[item.ProductID] += item.Quantity
				} else {
					itemsOrder[item.ProductID] = item.Quantity
				}
			}
		}
	}

	// if menuItem is in itemsOrder, then add item.Price * qnt(amount of this item in all orders)
	for _, item := range menu {
		if qnt, exists := itemsOrder[item.ID]; exists {
			total += float64(qnt) * item.Price
		}
	}

	return total, nil
}

func (s *AggregationSvcImpl) GetPopularItems() ([]models.PopItem, error) {
	var popItems []models.PopItem

	orders, err := s.order.GetOrders()
	if err != nil {
		return popItems, err
	}

	// makes a list of (productID - Quan)
	for _, order := range orders {
		if order.Status == "closed" {
			for _, item := range order.Items {
				i := existsPop(popItems, item.ProductID)
				if i == -1 {
					popItems = append(popItems, models.PopItem{Name: item.ProductID, Quan: item.Quantity})
				} else {
					popItems[i].Quan += item.Quantity
				}
			}
		}
	}

	popItems = sortByValueDesc(popItems)

	menu, err := s.menu.GetMenu()
	if err != nil {
		return nil, err
	}

	// replace ID with name from Menu
	for k, item := range popItems {
		i := existsMenu(menu, item.Name) // check if in menu
		if i == -1 {
			return nil, fmt.Errorf("item with id %s found in order is not in menu: %w", item.Name, ErrItemNotFound)
		}

		popItems[k].Name = menu[i].Name
	}

	// get only first 5
	if len(popItems) > 5 {
		popItems = popItems[:5]
	}

	for i := range popItems {
		popItems[i].Place = i + 1
	}
	return popItems, nil
}

func sortByValueDesc(pairs []models.PopItem) []models.PopItem {
	sorted := make([]models.PopItem, len(pairs))
	copy(sorted, pairs)

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Quan > sorted[j].Quan
	})

	return sorted
}

func existsPop(popItems []models.PopItem, id string) int {
	for i, item := range popItems {
		if item.Name == id {
			return i
		}
	}
	return -1
}
