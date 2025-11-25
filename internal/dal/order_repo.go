package dal

import (
	"database/sql"
	"fmt"
	"hot-coffee/models"
	"sync"
	"time"
)

type OrderDalImpl struct {
	db *sql.DB
	mu sync.Mutex
}

func NewOrderDal(db *sql.DB) *OrderDalImpl {
	return &OrderDalImpl{db: db}
}

type OrderDal interface {
	PostOrder(models.Order) error
	GetOrders() ([]models.Order, error)
	GetOrder(id string) (models.Order, error)
	UpdateOrders([]models.Order) error
	DeleteOrder(id string) error
	CloseOrder(id string) error
}

func (d *OrderDalImpl) PostOrder(order models.Order) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	tx, err := d.db.Begin()
	if err != nil {
		return fmt.Errorf("couldn't post new order:%w", err)
	}

	var total_price float64
	for _, item := range order.Items {
		total_price += item.Price * float64(item.Quantity)
	}

	_, err = tx.Exec(`INSERT INTO orders(order_id,status,customer_name,created_at,total_price)
	VALUES ($1,$2,$3,$4,$5)`, order.ID, order.Status, order.CustomerName, order.CreatedAt, total_price)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("culdn't insert new order into table:%w", err)
	}

	for _, item := range order.Items {
		_, err = tx.Exec(`INSERT INTO order_items(order_id, item_id, quantity, price) 
		VALUES($1,$2,$3,$4)`, order.ID, item.ProductID, item.Quantity, item.Price)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("couldn't insert order item details, item_id=%s :%w", item.ProductID, err)
		}
	}

	tm := time.Now()
	_, err = tx.Exec(`INSERT INTO order_status_history(order_id, status, updatetd_at) 
	VALUES($1,$2,$3)`, order.ID, order.Status, tm)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("couldn't insert data into order_status_history:%w", err)
	}

	return nil
}

func (d *OrderDalImpl) GetOrders() ([]models.Order, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	return d.GetOrdersUnlocked()
}

func (d *OrderDalImpl) GetOrdersUnlocked() ([]models.Order, error) {
	var orders []models.Order

	rows, err := d.db.Query(`SELECT order_id, customer_name, status, received_at FROM orders`)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no data:%w", err)
		}
		return nil, fmt.Errorf("error retrieving data:%w ", err)
	}
	defer rows.Close()

	for rows.Next() {
		order := &models.Order{}

		if err := rows.Scan(&order.ID, &order.CustomerName, &order.Status, &order.CreatedAt); err != nil {
			return nil, fmt.Errorf("couldn't scan order:%w", err)
		}

		rw, err := d.db.Query(`SELECT item_id, quantity,price FROM order_items WHERE order_id=$1`, order.ID)
		if err != nil {
			return nil, fmt.Errorf("error retrieving data:%w ", err)
		}
		defer rw.Close()

		for rw.Next() {
			item := &models.OrderItem{}
			if err = rw.Scan(&item.ProductID, &item.Quantity, &item.Price); err != nil {
				return nil, fmt.Errorf("couldn't scan order with id=%s:%w", order.ID, err)
			}
			order.Items = append(order.Items, *item)
		}
		orders = append(orders, *order)
	}

	return orders, nil
}

func (d *OrderDalImpl) GetOrder(id string) (models.Order, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	order := &models.Order{}

	rw := d.db.QueryRow(`SELECT order_id, customer_name, status, received_at FROM orders WHERE order_id=$1`, id)
	if err := rw.Scan(&order.ID, &order.CustomerName, &order.Status, &order.CreatedAt); err != nil {
		return *order, fmt.Errorf("couldn't scan order:%w", err)
	}

	rows, err := d.db.Query(`SELECT item_id, quantity,price FROM order_items WHERE order_id=$1`, order.ID)
	if err != nil {
		if err == sql.ErrNoRows {
			return *order, fmt.Errorf("no data:%w", err)
		}
		return *order, fmt.Errorf("error retrieving data:%w ", err)
	}
	defer rows.Close()

	for rows.Next() {
		item := &models.OrderItem{}
		if err = rw.Scan(&item.ProductID, &item.Quantity, &item.Price); err != nil {
			return *order, fmt.Errorf("couldn't scan order with id=%s:%w", order.ID, err)
		}
		order.Items = append(order.Items, *item)
	}

	return *order, nil
}

func (d *OrderDalImpl) UpdateOrders(orders []models.Order) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	// // make json format
	// data, err := json.MarshalIndent(orders, "", " ")
	// if err != nil {
	// 	return fmt.Errorf("couldn't marshal orders: %w", ErrInternalError)
	// }

	// // write
	// err = os.WriteFile(d.jsonPath, data, 0o644)
	// if err != nil {
	// 	return fmt.Errorf("couldn't write to orders.json: %w", ErrInternalError)
	// }

	return nil
}

func (d *OrderDalImpl) DeleteOrder(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	// orders, err := d.GetOrdersUnlocked()
	// if err != nil {
	// 	return err
	// }

	// found := false

	// var neworders []models.Order

	// for _, order := range orders {
	// 	if order.ID != id {
	// 		neworders = append(neworders, order)
	// 	} else {
	// 		found = true
	// 	}
	// }

	// if !found {
	// 	return fmt.Errorf("order wasn't found in orders.json: %w", ErrOrderNotFound)
	// }

	// // write back
	// data, err := json.MarshalIndent(neworders, "", " ")
	// if err != nil {
	// 	return fmt.Errorf("couldn't marshal orders: %w", ErrInternalError)
	// }

	// // write
	// err = os.WriteFile(d.jsonPath, data, 0o644)
	// if err != nil {
	// 	return fmt.Errorf("couldn't write to orders.json: %w", ErrInternalError)
	// }

	return nil
}

func (d *OrderDalImpl) CloseOrder(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	// orders, err := d.GetOrdersUnlocked()
	// if err != nil {
	// 	return err
	// }

	// found := false

	// var neworders []models.Order

	// for _, order := range orders {
	// 	if order.ID != id {
	// 		neworders = append(neworders, order)
	// 	} else {
	// 		if order.Status != "closed" {
	// 			order.Status = "closed"
	// 		} else {
	// 			return fmt.Errorf("order already closed: %w", ErrInvalidRequest)
	// 		}
	// 		neworders = append(neworders, order)
	// 		found = true
	// 	}
	// }

	// if !found {
	// 	return fmt.Errorf("order wasn't found in orders.json: %w", ErrOrderNotFound)
	// }

	// // return d.UpdateOrders(neworders)
	// // write back
	// data, err := json.MarshalIndent(neworders, "", " ")
	// if err != nil {
	// 	return fmt.Errorf("couldn't marshal orders: %w", ErrInternalError)
	// }

	// // write
	// err = os.WriteFile(d.jsonPath, data, 0o644)
	// if err != nil {
	// 	return fmt.Errorf("couldn't write to orders.json: %w", ErrInternalError)
	// }

	return nil
}
