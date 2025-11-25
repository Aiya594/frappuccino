package dal

import (
	"database/sql"
	"fmt"
	"hot-coffee/models"
	"sync"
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
	// get orders from JSON
	// items, err := d.GetOrdersUnlocked()
	// if err != nil {
	// 	return err
	// }

	// // append
	// items = append(items, order)

	// // write again
	// bytes, err := json.MarshalIndent(items, "", " ")
	// if err != nil {
	// 	return fmt.Errorf("coundn't marshal new order: %w", ErrInternalError)
	// }

	// err = os.WriteFile(d.jsonPath, bytes, 0o644)
	// if err != nil {
	// 	return fmt.Errorf("coundn't write new order: %w", ErrInternalError)
	// }

	return nil
}

func (d *OrderDalImpl) GetOrders() ([]models.Order, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	return d.GetOrdersUnlocked()
}

func (d *OrderDalImpl) GetOrdersUnlocked() ([]models.Order, error) {
	var orders []models.Order
	// type Order struct {
	// 	ID           string      `json:"order_id"`
	// 	CustomerName string      `json:"customer_name"`
	// 	Items        []OrderItem `json:"items"`
	// 	Status       string      `json:"status"`
	// 	CreatedAt    string      `json:"created_at"`
	// }
	// type OrderItem struct {
	// 	ProductID string `json:"product_id"`
	// 	Quantity  int    `json:"quantity"`
	//	Price     float64 `json:"price"` //????
	// }

	tx, err := d.db.Begin()
	if err != nil {
		return orders, fmt.Errorf("couldn't get orders:%w", err)
	}
	defer tx.Rollback()

	rows, err := tx.Query(`SELECT order_id, customer_name, status, recieved_at FROM orders`)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no data:%w", err)
		}
		return nil, fmt.Errorf("error retrieving data:%w ", err)
	}

	for rows.Next() {
		order := &models.Order{}

		if err := rows.Scan(&order.ID, &order.CustomerName, &order.Status, &order.CreatedAt); err != nil {
			return nil, fmt.Errorf("couldn't scan order:%w", err)
		}

		rw, err := tx.Query(`SELECT item_id, quantity,price FROM order_items WHERE order_id=$1`, order.ID)
		if err != nil {
			if err == sql.ErrNoRows {
				return nil, fmt.Errorf("no data:%w", err)
			}
			return nil, fmt.Errorf("error retrieving data:%w ", err)
		}
		for rw.Next() {
			item := &models.OrderItem{}
			if err = rw.Scan(&item.ProductID, &item.Quantity, &item.Price); err != nil {
				return nil, fmt.Errorf("couldn't scan order with id=%s:%w", order.ID, err)
			}
			order.Items = append(order.Items, *item)
		}
		orders = append(orders, *order)
	}

	return orders, tx.Commit()
}

func (d *OrderDalImpl) GetOrder(id string) (models.Order, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	order := &models.Order{}

	tx, err := d.db.Begin()
	if err != nil {
		return *order, fmt.Errorf("couldn't get order:%w", err)
	}
	defer tx.Rollback()

	rw := tx.QueryRow(`SELECT order_id, customer_name, status, recieved_at FROM orders WHERE order_id=$1`, id)
	if err := rw.Scan(&order.ID, &order.CustomerName, &order.Status, &order.CreatedAt); err != nil {
		return *order, fmt.Errorf("couldn't scan order:%w", err)
	}
	rows, err := tx.Query(`SELECT item_id, quantity,price FROM order_items WHERE order_id=$1`, order.ID)
	if err != nil {
		if err == sql.ErrNoRows {
			return *order, fmt.Errorf("no data:%w", err)
		}
		return *order, fmt.Errorf("error retrieving data:%w ", err)
	}
	for rows.Next() {
		item := &models.OrderItem{}
		if err = rw.Scan(&item.ProductID, &item.Quantity, &item.Price); err != nil {
			return *order, fmt.Errorf("couldn't scan order with id=%s:%w", order.ID, err)
		}
		order.Items = append(order.Items, *item)
	}

	return *order, tx.Commit()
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
