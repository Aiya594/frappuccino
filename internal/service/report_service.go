package service

import (
	"errors"
	"fmt"
	"hot-coffee/internal/dal"
	"hot-coffee/models"
	"sort"
	"strings"
	"time"
)

type IReportSvc interface {
	ListOrderedItems(start, end string) (map[string]float64, error)
	GetTotalSales() (float64, error)
	GetPopularItems() ([]models.PopItem, error)
}

type ReportSvcImpl struct {
	reportDal dal.IReportDal
	order     OrderService
	menu      MenuService
}

func NewReportSvc(reportDal dal.IReportDal, order OrderService, menu MenuService) *ReportSvcImpl {
	return &ReportSvcImpl{
		reportDal: reportDal,
		order:     order,
		menu:      menu,
	}
}

var ErrInvalidDate = errors.New("invalid date format")

func (s *ReportSvcImpl) ListOrderedItems(start, end string) (map[string]float64, error) {
	var startDate, endDate *time.Time
	layout := "2006-01-02"
	start = strings.TrimSpace(start)
	end = strings.TrimSpace(end)

	if start != "" && end != "" {
		t, err := time.Parse(layout, start)
		if err != nil {
			return nil, fmt.Errorf("invalid startDate format, expected YYYY-MM-DD:%w", ErrInvalidDate)
		}
		startDate = &t
		t, err = time.Parse(layout, end)
		if err != nil {
			return nil, fmt.Errorf("invalid endDate format, expected YYYY-MM-DD:%w", ErrInvalidDate)
		}
		endDate = &t

		if startDate.After(*endDate) {
			return nil, fmt.Errorf("startDate cannot be after endDate:%w", ErrInvalidDate)
		}
	}

	startDate = nil
	endDate = nil

	return s.reportDal.ListOrderedItems(startDate, endDate)
}

func (s *ReportSvcImpl) GetTotalSales() (float64, error) {
	// var total float64

	// menu, err := s.menu.GetMenu()
	// if err != nil {
	// 	return total, err
	// }

	// orders, err := s.order.GetOrders()
	// if err != nil {
	// 	return total, err
	// }

	// itemsOrder := make(map[string]int) // product_id -> quantity from orders
	// for _, order := range orders {
	// 	if order.Status == "closed" {
	// 		for _, item := range order.Items {
	// 			if _, exists := itemsOrder[item.ProductID]; exists {
	// 				itemsOrder[item.ProductID] += item.Quantity
	// 			} else {
	// 				itemsOrder[item.ProductID] = item.Quantity
	// 			}
	// 		}
	// 	}
	// }

	// // if menuItem is in itemsOrder, then add item.Price * qnt(amount of this item in all orders)
	// for _, item := range menu {
	// 	if qnt, exists := itemsOrder[item.ID]; exists {
	// 		total += float64(qnt) * item.Price
	// 	}
	// }

	return s.reportDal.GetTotalSales()
}

func (s *ReportSvcImpl) GetPopularItems() ([]models.PopItem, error) {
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
