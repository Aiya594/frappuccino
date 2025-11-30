package dal

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"frappuccino/models"
)

type ReportDalImpl struct {
	db *sql.DB
	mu sync.Mutex
}

func NewReportDal(db *sql.DB) *ReportDalImpl {
	return &ReportDalImpl{db: db}
}

type IReportDal interface {
	ListOrderedItems(start, end *time.Time) (map[string]float64, error)
	GetTotalSales() (float64, error)
	GetPopularItems() ([]models.PopItem, error)
	Search(query string, filters []string, minPrice, maxPrice *float64) (*models.SearchResult, error)
	GetOrderedItemsByPeriod(period, month, year string) ([]map[string]int, error)
}

func (r *ReportDalImpl) ListOrderedItems(start, end *time.Time) (map[string]float64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	var rows *sql.Rows
	var err error

	if start != nil && end != nil {
		rows, err = r.db.Query(`SELECT mi.name, sum(quantity) from order_items oi
		JOIN menu_items mi ON mi.item_id=oi.item_id
		JOIN orders o ON o.order_id=oi.order_id
		WHERE o.created_at >= $1 AND o.created_at < $2
		GROUP BY oi.item_id, mi.name`, start, end.AddDate(0, 0, 1))
	} else {
		rows, err = r.db.Query(`SELECT mi.name, sum(quantity) from order_items oi
		JOIN menu_items mi ON mi.item_id=oi.item_id
		JOIN orders o ON o.order_id=oi.order_id
		GROUP BY oi.item_id, mi.name`)
	}

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no data:%w", err)
		}
		return nil, fmt.Errorf("couldn't get data:%w", err)
	}
	defer rows.Close()

	ordered_items := make(map[string]float64)

	for rows.Next() {
		var name string
		var qnt float64
		err = rows.Scan(&name, &qnt)
		if err != nil {
			return nil, fmt.Errorf("couldn't scan details:%w", err)
		}
		ordered_items[name] = qnt
	}

	return ordered_items, nil
}

func (s *ReportDalImpl) GetTotalSales() (float64, error) {
	var result float64 = 0
	query := `SELECT SUM(oi.quantity * mi.price)
	FROM orders o
	JOIN order_items oi ON o.order_id = oi.order_id
	JOIN menu_items mi ON oi.item_id = mi.item_id
	WHERE o.status = 'closed'`

	row := s.db.QueryRow(query)
	if err := row.Scan(&result); err != nil {
		return 0, err
	}

	return result, nil
}

func (s *ReportDalImpl) GetPopularItems() ([]models.PopItem, error) {
	pop_items := []models.PopItem{}

	rows, err := s.db.Query(`SELECT 
    mi.name,
    SUM(oi.quantity) AS total_ordered
FROM order_items oi
JOIN menu_items mi ON mi.item_id = oi.item_id
JOIN orders o ON o.order_id = oi.order_id
WHERE o.status = 'closed'
GROUP BY mi.item_id, mi.name
ORDER BY total_ordered DESC;
`)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no data:%w", err)
		}
		return nil, fmt.Errorf("error retrieving data:%w ", err)
	}
	defer rows.Close()

	place := 1
	for rows.Next() {
		item := models.PopItem{}
		if err := rows.Scan(&item.Name, &item.Quan); err != nil {
			return nil, fmt.Errorf("couldn't scan :%w", err)
		}
		item.Place = place
		place++
		pop_items = append(pop_items, item)
	}
	return pop_items, nil
}

func (r *ReportDalImpl) Search(query string, filters []string, minPrice, maxPrice *float64) (*models.SearchResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	result := &models.SearchResult{
		MenuItems: []models.MenuItemSearchResult{},
		Orders:    []models.OrderSearchResult{},
	}

	// Split query into words and build pattern like %chocolate%cake%
	words := strings.Fields(query)
	searchPattern := "%"
	for _, word := range words {
		searchPattern += word + "%"
	}

	// Determine what to search based on filters
	searchMenu := false
	searchOrders := false

	if len(filters) == 0 || contains(filters, "all") {
		searchMenu = true
		searchOrders = true
	} else {
		searchMenu = contains(filters, "menu")
		searchOrders = contains(filters, "orders")
	}

	// Search menu items
	if searchMenu {
		menuQuery := `
			SELECT item_id, name, description, price
			FROM menu_items
			WHERE (LOWER(name) LIKE LOWER($1) OR LOWER(description) LIKE LOWER($1))`

		if minPrice != nil {
			menuQuery += fmt.Sprintf(" AND price >= %f", *minPrice)
		}
		if maxPrice != nil {
			menuQuery += fmt.Sprintf(" AND price <= %f", *maxPrice)
		}

		rows, err := r.db.Query(menuQuery, searchPattern)
		if err != nil && err != sql.ErrNoRows {
			return nil, fmt.Errorf("error searching menu: %w", err)
		}
		if rows != nil {
			defer rows.Close()
			for rows.Next() {
				var item models.MenuItemSearchResult
				if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price); err != nil {
					return nil, fmt.Errorf("error scanning menu item: %w", err)
				}
				result.MenuItems = append(result.MenuItems, item)
			}
		}
	}

	// Search orders
	if searchOrders {
		orderQuery := `
			SELECT DISTINCT o.order_id, o.customer_name, o.total_price
			FROM orders o
			LEFT JOIN order_items oi ON o.order_id = oi.order_id
			LEFT JOIN menu_items mi ON oi.item_id = mi.item_id
			WHERE (LOWER(o.customer_name) LIKE LOWER($1) OR LOWER(mi.name) LIKE LOWER($1))`

		if minPrice != nil {
			orderQuery += fmt.Sprintf(" AND o.total_price >= %f", *minPrice)
		}
		if maxPrice != nil {
			orderQuery += fmt.Sprintf(" AND o.total_price <= %f", *maxPrice)
		}

		rows, err := r.db.Query(orderQuery, searchPattern)
		if err != nil && err != sql.ErrNoRows {
			return nil, fmt.Errorf("error searching orders: %w", err)
		}
		if rows != nil {
			defer rows.Close()
			for rows.Next() {
				var order models.OrderSearchResult
				if err := rows.Scan(&order.ID, &order.CustomerName, &order.Total); err != nil {
					return nil, fmt.Errorf("error scanning order: %w", err)
				}

				// Get items for this order
				itemRows, err := r.db.Query(`
					SELECT mi.name
					FROM order_items oi
					JOIN menu_items mi ON oi.item_id = mi.item_id
					WHERE oi.order_id = $1`, order.ID)
				if err == nil {
					defer itemRows.Close()
					for itemRows.Next() {
						var itemName string
						if err := itemRows.Scan(&itemName); err == nil {
							order.Items = append(order.Items, itemName)
						}
					}
				}

				result.Orders = append(result.Orders, order)
			}
		}
	}

	result.TotalMatches = len(result.MenuItems) + len(result.Orders)

	return result, nil
}

// check if a slice contains a string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func (r *ReportDalImpl) GetOrderedItemsByPeriod(period, month, year string) ([]map[string]int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	var results []map[string]int

	if period == "day" {
		// Group by day within a specific month
		monthNum := monthNameToNumber(month)
		if monthNum == 0 {
			return nil, fmt.Errorf("invalid month name: %s", month)
		}

		currentYear := time.Now().Year()
		if year != "" {
			parsedYear, err := strconv.Atoi(year)
			if err != nil {
				return nil, fmt.Errorf("invalid year: %s", year)
			}
			currentYear = parsedYear
		}

		query := `
			SELECT EXTRACT(DAY FROM o.created_at) as day, COUNT(oi.item_id) as total
			FROM orders o
			JOIN order_items oi ON o.order_id = oi.order_id
			WHERE EXTRACT(MONTH FROM o.created_at) = $1 AND EXTRACT(YEAR FROM o.created_at) = $2
			GROUP BY day
			ORDER BY day`

		rows, err := r.db.Query(query, monthNum, currentYear)
		if err != nil {
			return nil, fmt.Errorf("error querying by day: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var day int
			var total int
			if err := rows.Scan(&day, &total); err != nil {
				return nil, fmt.Errorf("error scanning day data: %w", err)
			}
			results = append(results, map[string]int{strconv.Itoa(day): total})
		}

	} else if period == "month" {
		// Group by month within a specific year
		currentYear := time.Now().Year()
		if year != "" {
			parsedYear, err := strconv.Atoi(year)
			if err != nil {
				return nil, fmt.Errorf("invalid year: %s", year)
			}
			currentYear = parsedYear
		}

		query := `
			SELECT EXTRACT(MONTH FROM o.created_at) as month, COUNT(oi.item_id) as total
			FROM orders o
			JOIN order_items oi ON o.order_id = oi.order_id
			WHERE EXTRACT(YEAR FROM o.created_at) = $1
			GROUP BY month
			ORDER BY month`

		rows, err := r.db.Query(query, currentYear)
		if err != nil {
			return nil, fmt.Errorf("error querying by month: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var month int
			var total int
			if err := rows.Scan(&month, &total); err != nil {
				return nil, fmt.Errorf("error scanning month data: %w", err)
			}
			monthName := monthNumberToName(month)
			results = append(results, map[string]int{monthName: total})
		}
	}

	return results, nil
}

// convert month name to number
func monthNameToNumber(name string) int {
	months := map[string]int{
		"january": 1, "february": 2, "march": 3, "april": 4,
		"may": 5, "june": 6, "july": 7, "august": 8,
		"september": 9, "october": 10, "november": 11, "december": 12,
	}
	return months[strings.ToLower(name)]
}

// convert month number to name
func monthNumberToName(num int) string {
	months := []string{
		"january", "february", "march", "april", "may", "june",
		"july", "august", "september", "october", "november", "december",
	}
	if num < 1 || num > 12 {
		return ""
	}
	return months[num-1]
}
