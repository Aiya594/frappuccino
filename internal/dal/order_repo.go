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

func (d *OrderDalImpl) BatchProcessOrders(orders []models.BatchOrderRequest, menuItems []models.MenuItem, inventory []models.InventoryItem) (*models.BatchProcessResult, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	tx, err := d.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("couldn't begin transaction: %w", err)
	}

	result := &models.BatchProcessResult{
		ProcessedOrders: []models.ProcessedOrder{},
		Summary: models.BatchSummary{
			TotalOrders:      len(orders),
			Accepted:         0,
			Rejected:         0,
			TotalRevenue:     0,
			InventoryUpdates: []models.InventoryUpdate{},
		},
	}

	// Track total inventory usage across all orders
	totalInventoryNeeds := make(map[string]float64)

	// Create menu and inventory maps for quick lookup
	menuMap := make(map[string]models.MenuItem)
	for _, item := range menuItems {
		menuMap[item.ID] = item
	}

	inventoryMap := make(map[string]float64)
	for _, item := range inventory {
		inventoryMap[item.IngredientID] = item.Quantity
	}

	// Process each order
	for _, orderReq := range orders {
		processedOrder := models.ProcessedOrder{
			CustomerName: orderReq.CustomerName,
			Status:       "accepted",
		}

		// Calculate ingredient needs for this order
		orderNeeds := make(map[string]float64)
		orderTotal := 0.0

		validOrder := true
		for _, item := range orderReq.Items {
			menuItem, exists := menuMap[item.MenuItemID]
			if !exists {
				processedOrder.Status = "rejected"
				processedOrder.Reason = "menu_item_not_found"
				validOrder = false
				break
			}

			orderTotal += menuItem.Price * float64(item.Quantity)

			// Calculate ingredient needs
			for _, ingr := range menuItem.Ingredients {
				needed := ingr.Quantity * float64(item.Quantity)
				orderNeeds[ingr.IngredientID] += needed
			}
		}

		if !validOrder {
			result.ProcessedOrders = append(result.ProcessedOrders, processedOrder)
			result.Summary.Rejected++
			continue
		}

		// Check if we have enough inventory (considering all previous orders in this batch)
		hasEnoughInventory := true
		for ingrID, needed := range orderNeeds {
			available := inventoryMap[ingrID]
			totalNeeded := totalInventoryNeeds[ingrID] + needed

			if totalNeeded > available {
				processedOrder.Status = "rejected"
				processedOrder.Reason = "insufficient_inventory"
				hasEnoughInventory = false
				break
			}
		}

		if !hasEnoughInventory {
			result.ProcessedOrders = append(result.ProcessedOrders, processedOrder)
			result.Summary.Rejected++
			continue
		}

		// Reserve inventory for this order
		for ingrID, needed := range orderNeeds {
			totalInventoryNeeds[ingrID] += needed
		}

		// Generate order ID
		orderID := fmt.Sprintf("batch_order_%d", time.Now().UnixNano())

		// Insert order into database
		createdAt := time.Now().Format(time.RFC3339)
		_, err = tx.Exec(`INSERT INTO orders(order_id, status, customer_name, created_at, total_price) VALUES ($1, $2, $3, $4, $5)`,
			orderID, "open", orderReq.CustomerName, createdAt, orderTotal)
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("couldn't insert order: %w", err)
		}

		// Insert order items
		for _, item := range orderReq.Items {
			menuItem := menuMap[item.MenuItemID]
			price := menuItem.Price * float64(item.Quantity)

			_, err = tx.Exec(`INSERT INTO order_items(order_id, item_id, quantity, price) VALUES ($1, $2, $3, $4)`,
				orderID, item.MenuItemID, item.Quantity, price)
			if err != nil {
				tx.Rollback()
				return nil, fmt.Errorf("couldn't insert order items: %w", err)
			}
		}

		// Insert order status history
		_, err = tx.Exec(`INSERT INTO order_status_history(order_id, status, updated_at) VALUES ($1, $2, $3)`,
			orderID, "open", time.Now())
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("couldn't insert order status history: %w", err)
		}

		processedOrder.OrderID = orderID
		processedOrder.Total = orderTotal
		result.ProcessedOrders = append(result.ProcessedOrders, processedOrder)
		result.Summary.Accepted++
		result.Summary.TotalRevenue += orderTotal
	}

	// Update inventory in database
	for ingrID, used := range totalInventoryNeeds {
		newQuantity := inventoryMap[ingrID] - used

		_, err = tx.Exec(`UPDATE inventory SET quantity = $1 WHERE ingr_id = $2`, newQuantity, ingrID)
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("couldn't update inventory: %w", err)
		}

		_, err = tx.Exec(`UPDATE inventory_transaction SET quantity_changed = $1 WHERE ingr_id = $2`, used, ingrID)
		if err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("couldn't update inventory transaction: %w", err)
		}

		// Find ingredient name
		var ingrName string
		for _, item := range inventory {
			if item.IngredientID == ingrID {
				ingrName = item.Name
				break
			}
		}

		result.Summary.InventoryUpdates = append(result.Summary.InventoryUpdates, models.InventoryUpdate{
			IngredientID:  ingrID,
			Name:          ingrName,
			QuantityUsed:  used,
			Remaining:     newQuantity,
		})
	}

	err = tx.Commit()
	if err != nil {
		return nil, fmt.Errorf("couldn't commit transaction: %w", err)
	}

	return result, nil
}