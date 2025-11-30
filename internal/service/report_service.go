package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"frappuccino/internal/dal"
	"frappuccino/models"
)

type IReportSvc interface {
	ListOrderedItems(start, end string) (map[string]float64, error)
	GetTotalSales() (float64, error)
	GetPopularItems() ([]models.PopItem, error)
	Search(query, filter string, minPrice, maxPrice *float64) (*models.SearchResult, error)
	GetOrderedItemsByPeriod(period, month, year string) (*models.PeriodResult, error)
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

		if startDate != nil && endDate != nil && endDate.Before(*startDate) {
			return nil, fmt.Errorf("startDate cannot be after endDate:%w", ErrInvalidDate)
		}

	} else {
		startDate = nil
		endDate = nil
	}

	return s.reportDal.ListOrderedItems(startDate, endDate)
}

func (s *ReportSvcImpl) GetTotalSales() (float64, error) {
	return s.reportDal.GetTotalSales()
}

func (s *ReportSvcImpl) GetPopularItems() ([]models.PopItem, error) {
	popItems, err := s.reportDal.GetPopularItems()
	if err != nil {
		return nil, err
	}
	return popItems[:5], nil
}

func (s *ReportSvcImpl) Search(query, filter string, minPrice, maxPrice *float64) (*models.SearchResult, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, fmt.Errorf("search query cannot be empty: %w", ErrInvalidInput)
	}

	filter = strings.TrimSpace(filter)
	var filters []string
	if filter == "" {
		filters = []string{"all"}
	} else {
		filters = strings.Split(filter, ",")
		for i := range filters {
			filters[i] = strings.TrimSpace(filters[i])
		}
	}

	// Validate filters
	validFilters := map[string]bool{"menu": true, "orders": true, "all": true}
	for _, f := range filters {
		if !validFilters[f] {
			return nil, fmt.Errorf("invalid filter '%s': must be 'menu', 'orders', or 'all': %w", f, ErrInvalidInput)
		}
	}

	// Validate price range
	if minPrice != nil && maxPrice != nil {
		if *minPrice > *maxPrice {
			return nil, fmt.Errorf("minPrice cannot be greater than maxPrice: %w", ErrInvalidInput)
		}
	}

	if minPrice != nil && *minPrice < 0 {
		return nil, fmt.Errorf("minPrice cannot be negative: %w", ErrInvalidInput)
	}

	if maxPrice != nil && *maxPrice < 0 {
		return nil, fmt.Errorf("maxPrice cannot be negative: %w", ErrInvalidInput)
	}

	return s.reportDal.Search(query, filters, minPrice, maxPrice)
}

func (s *ReportSvcImpl) GetOrderedItemsByPeriod(period, month, year string) (*models.PeriodResult, error) {
	period = strings.TrimSpace(strings.ToLower(period))

	if period != "day" && period != "month" {
		return nil, fmt.Errorf("invalid period: must be 'day' or 'month': %w", ErrInvalidInput)
	}

	if period == "day" {
		month = strings.TrimSpace(strings.ToLower(month))
		if month == "" {
			return nil, fmt.Errorf("month parameter is required when period=day: %w", ErrInvalidInput)
		}
	}

	orderedItems, err := s.reportDal.GetOrderedItemsByPeriod(period, month, year)
	if err != nil {
		return nil, err
	}

	result := &models.PeriodResult{
		Period:       period,
		OrderedItems: orderedItems,
	}

	if period == "day" {
		result.Month = month
	}
	if year != "" {
		result.Year = year
	}

	return result, nil
}
