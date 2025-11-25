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
	// check existence
	// jsonFile, err := os.OpenFile(d.jsonPath, os.O_RDWR|os.O_CREATE, 0o644)
	// if err != nil {
	// 	return nil, fmt.Errorf("couldn't open orders.json: %w", ErrInternalError)
	// }

	// // read json file
	// bytes, err := io.ReadAll(jsonFile)
	// if err != nil {
	// 	return nil, fmt.Errorf("couldn't read orders.json: %w", ErrInternalError)
	// }
	// defer jsonFile.Close()
	// if len(bytes) == 0 {
	// 	return nil, nil
	// }
	//

	// err = json.Unmarshal(bytes, &orders)
	// if err != nil {
	// 	return nil, fmt.Errorf("couldn't unmarshal orders.json: %w", ErrInternalError)
	// }

	return orders, nil
}

func (d *OrderDalImpl) GetOrder(id string) (models.Order, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var res models.Order

	// orders, err := d.GetOrdersUnlocked()
	// if err != nil {
	// 	return res, err
	// }

	// for _, order := range orders {
	// 	if order.ID == id {
	// 		return order, nil
	// 	}
	// }

	return res, fmt.Errorf("order wasn't found in orders.json: %w", ErrOrderNotFound)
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
