package dal

import (
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"frappuccino/models"

	"github.com/lib/pq"
)

type OrderDalImpl struct {
	db   *sql.DB
	mu   sync.Mutex
	menu MenuDal
}

func NewOrderDal(db *sql.DB, menu MenuDal) *OrderDalImpl {
	return &OrderDalImpl{db: db, menu: menu}
}

type OrderDal interface {
	PostOrder(models.Order) error
	GetOrders() ([]models.Order, error)
	GetOrder(id string) (models.Order, error)
	UpdateOrders([]models.Order) error
	DeleteOrder(id string) error
	CloseOrder(id string) error
	BatchProcessOrders(orders []models.BatchOrderRequest, menuItems []models.MenuItem, inventory []models.InventoryItem) (*models.BatchProcessResult, error)
}

func (d *OrderDalImpl) GetOrders() ([]models.Order, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	return d.GetOrdersUnlocked()
}

func (d *OrderDalImpl) GetOrdersUnlocked() ([]models.Order, error) {
	var orders []models.Order

	rows, err := d.db.Query(`SELECT order_id, customer_name, status, created_at FROM orders`)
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

		rw, err := d.db.Query(`SELECT item_id, quantity FROM order_items WHERE order_id=$1`, order.ID)
		if err != nil {
			return nil, fmt.Errorf("error retrieving data:%w ", err)
		}
		defer rw.Close()

		for rw.Next() {
			item := &models.OrderItem{}
			if err = rw.Scan(&item.ProductID, &item.Quantity); err != nil {
				return nil, fmt.Errorf("couldn't scan order with id=%s:%w", order.ID, err)
			}
			// price, err := d.getPriceFromMenu()
			order.Items = append(order.Items, *item)
		}
		orders = append(orders, *order)
	}

	return orders, nil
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
		price, err := d.getPriceFromMenu(item)
		if err != nil {
			return fmt.Errorf("couldn't get the price for menu item to calculate total_price:%w", err)
		}
		total_price += price * float64(item.Quantity)
	}

	_, err = tx.Exec(`INSERT INTO orders(order_id,status,customer_name,created_at,total_price)
	VALUES ($1,$2,$3,$4,$5)`, order.ID, order.Status, order.CustomerName, order.CreatedAt, total_price)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("culdn't insert new order into table:%w", err)
	}

	for _, item := range order.Items {
		price, err := d.getPriceFromMenu(item)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("couldn't get the price for menu item:%w", err)
		}
		_, err = tx.Exec(`INSERT INTO order_items(order_id, item_id, quantity,price) 
		VALUES($1,$2,$3,$4)`, order.ID, item.ProductID, item.Quantity, price*float64(item.Quantity))
		if err != nil {
			var pqErr *pq.Error
			if errors.As(err, &pqErr) {
				if pqErr.Code == "23505" {
					// duplicate key (unique constraint violation)
					tx.Rollback()
					return fmt.Errorf("couldn't insert order item details for order_id=%s, item_id=%s :%w", order.ID, item.ProductID, ErrDuplicate)
				}
			}
			tx.Rollback()
			return fmt.Errorf("couldn't insert order item details, item_id=%s :%w", item.ProductID, err)
		}
	}

	tm := time.Now()
	_, err = tx.Exec(`INSERT INTO order_status_history(order_id, status, updated_at)
	VALUES($1,$2,$3)`, order.ID, order.Status, tm)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("couldn't insert data into order_status_history:%w", err)
	}

	return tx.Commit()
}

func (d *OrderDalImpl) GetOrder(id string) (models.Order, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	order := &models.Order{}

	rw, err := d.db.Query(`SELECT order_id, customer_name, status, created_at FROM orders WHERE order_id=$1`, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return *order, fmt.Errorf("no data:%w", err)
		}
		return *order, err
	}
	defer rw.Close()

	if rw.Next() {
		if err := rw.Scan(&order.ID, &order.CustomerName, &order.Status, &order.CreatedAt); err != nil {
			return *order, fmt.Errorf("couldn't scan order:%w", err)
		}
	} else {
		return *order, fmt.Errorf("order with id=%s was not foundin data:%w", id, ErrOrderNotFound)
	}

	rows, err := d.db.Query(`SELECT item_id, quantity FROM order_items WHERE order_id=$1`, order.ID)
	if err != nil {
		if err == sql.ErrNoRows {
			return *order, fmt.Errorf("no data:%w", err)
		}
		return *order, fmt.Errorf("error retrieving data:%w ", err)
	}
	defer rows.Close()

	for rows.Next() {
		item := &models.OrderItem{}
		if err = rows.Scan(&item.ProductID, &item.Quantity); err != nil {
			return *order, fmt.Errorf("couldn't scan order with id=%s:%w", order.ID, err)
		}
		order.Items = append(order.Items, *item)
	}

	return *order, nil
}

func (d *OrderDalImpl) UpdateOrders(orders []models.Order) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	tx, err := d.db.Begin()
	if err != nil {
		return fmt.Errorf("couldn't update order:%w", err)
	}

	for _, order := range orders {
		err = d.updateOrder(tx, order)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (d *OrderDalImpl) updateOrder(tx *sql.Tx, order models.Order) error {
	var total_price float64
	for _, item := range order.Items {
		price, err := d.getPriceFromMenu(item)
		if err != nil {
			return fmt.Errorf("couldn't get the price for menu item")
		}
		total_price += price
	}

	_, err := tx.Exec(`UPDATE orders SET customer_name=$1, total_price=$2 WHERE order_id=$3`,
		order.CustomerName, total_price, order.ID)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("couldn't update order with id=%s : %w", order.ID, err)
	}

	_, err = tx.Exec(`DELETE FROM order_items WHERE order_id=$1`, order.ID)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("couldn't update order_items for order with id=%s : %w", order.ID, err)
	}

	for _, item := range order.Items {
		price, err := d.getPriceFromMenu(item)
		if err != nil {
			return fmt.Errorf("couldn't get the price for menu item")
		}
		_, err = tx.Exec(`INSERT INTO order_items(order_id, item_id, quantity, price) 
			VALUES($1,$2,$3,$4)`,
			order.ID, item.ProductID, item.Quantity, price*float64(item.Quantity))
		if err != nil {
			// needed to cattch error when trying to insert duplicate data
			var pqErr *pq.Error
			if errors.As(err, &pqErr) {
				if pqErr.Code == "23505" {
					// duplicate key (unique constraint violation)
					tx.Rollback()
					return fmt.Errorf("couldn't insert order item details for order_id=%s, item_id=%s :%w", order.ID, item.ProductID, ErrDuplicate)
				}
			}
			tx.Rollback()
			return fmt.Errorf("couldn't insert order item details for order_id=%s, item_id=%s :%w", order.ID, item.ProductID, err)
		}
	}
	return nil
}

func (d *OrderDalImpl) DeleteOrder(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	_, err := d.db.Exec(`DELETE FROM orders WHERE order_id=$1`, id)
	if err != nil {
		return fmt.Errorf("couldn't delete order with id=%s:%w", id, err)
	}

	return nil
}

func (d *OrderDalImpl) CloseOrder(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	tx, err := d.db.Begin()
	if err != nil {
		return fmt.Errorf("coudln't close order:%w", err)
	}

	close := "closed"
	_, err = tx.Exec(`UPDATE orders SET status=$1 WHERE order_id=$2`, close, id)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("coudln't update order status:%w", err)
	}

	var orderExists bool
	err = tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM orders WHERE order_id = $1)`, id).Scan(&orderExists)
	if err != nil {
		return fmt.Errorf("error checking if order exists: %w", err)
	}
	if !orderExists {
		return fmt.Errorf("order_id %s does not exist in orders table", id)
	}

	_, err = tx.Exec(`INSERT INTO order_status_history(order_id, status) VALUES($1,$2)`, id, close)
	if err != nil {
		return fmt.Errorf("coudln't close order with id=%s:%w", id, err)
	}

	return tx.Commit()
}

func (d *OrderDalImpl) getPriceFromMenu(orderItem models.OrderItem) (float64, error) {
	var price float64

	menu, err := d.menu.GetMenuUnLocked()
	if err != nil {
		return price, err
	}

	menuItems := make(map[string]float64)
	for _, item := range menu {
		menuItems[item.ID] = item.Price
	}

	price = menuItems[orderItem.ProductID]
	return price, nil
}
