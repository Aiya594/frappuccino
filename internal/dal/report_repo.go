package dal

import (
	"database/sql"
	"fmt"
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
