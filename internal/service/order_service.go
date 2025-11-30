package service

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"frappuccino/internal/dal"
	"frappuccino/models"
)

var (
	ErrEmptyOrder     = errors.New("empty order with no items")
	ErrNegativeOrder  = errors.New("quantity less than 1")
	ErrInvalidInput   = errors.New("invalid input")
	ErrNotEnough      = errors.New("not enough ingredietns in inventory")
	ErrItemNotFound   = errors.New("item wasn't not found")
	ErrDuplicateOrder = errors.New("such order exists")
	ErrAlreadyClosed  = errors.New("order already closed")
)

type OrderService interface {
	PostOrder(models.Order) (models.Order, error)
	GetOrders() ([]models.Order, error)
	GetOrder(id string) (models.Order, error)
	UpdateOrder(id string, order models.Order) (models.Order, error)
	DeleteOrder(id string) error
	CloseOrder(id string) error
	BatchProcessOrders(batchReq models.BatchOrdersRequest) (*models.BatchProcessResult, error)
}

type OrderServiceImpl struct {
	orderDal  dal.OrderDal
	menu      MenuService
	inventory InventoryService
}

func NewOrderServiceImpl(orderDal dal.OrderDal, menu MenuService, inventory InventoryService) *OrderServiceImpl {
	return &OrderServiceImpl{
		orderDal:  orderDal,
		menu:      menu,
		inventory: inventory,
	}
}

func (s *OrderServiceImpl) PostOrder(order models.Order) (models.Order, error) {
	// check order details
	order.ID = strings.TrimSpace(order.ID)
	order.Status = "open"
	order.CreatedAt = time.Now().Format(time.RFC3339)
	order.CustomerName = strings.TrimSpace(order.CustomerName)

	if len(order.Items) == 0 || len(order.Items) > 200 {
		return order, fmt.Errorf("number of order items must be not greater tahan 200 and not less than 1:%w", ErrInvalidInput)
	}

	if order.CustomerName == "" {
		return order, fmt.Errorf("empty customer name: %w", ErrEmptyField)
	}

	if len(order.CustomerName) > 256 {
		return order, fmt.Errorf("customer name length is too long (max 256): %w", ErrInvalidInput)
	}

	for _, item := range order.Items {
		if item.Quantity >= 100 {
			return order, fmt.Errorf("cannot get more than 100 units of each item in one order:%w", ErrItemFields)
		}
		item.ProductID = strings.TrimSpace(item.ProductID)
		if item.ProductID == "" {
			return order, fmt.Errorf("no productID for an order item: %w", ErrEmptyField)
		}
		if item.Quantity < 1 {
			return order, fmt.Errorf("invalid order: %w", ErrNegativeOrder)
		}
	}

	// check if ID was given for next block
	customID := true
	if order.ID == "" {
		customID = false
		newID := "order"
		order.ID = newID
	} else {
		err := noEscapes(order.ID)
		if err != nil {
			return order, fmt.Errorf("%w: name field", err)
		}
	}

	allorders, err := s.orderDal.GetOrders()
	if err != nil {
		return order, err
	}

	// checking OR generating uniq ID
	i := 1
	for true {
		newID := order.ID
		if !customID {
			newID = order.ID + strconv.Itoa(i)
		}
		duplicate := false
		for _, item := range allorders {
			if item.ID == newID {
				duplicate = true
				break
			}
		}
		if duplicate {
			if customID {
				return order, fmt.Errorf("duplicate id: %w", ErrDuplicateOrder)
			}
			i++
			continue
		}
		order.ID = newID
		break
	}

	if len(order.ID) > 256 {
		return order, fmt.Errorf("customer name length is too long (max 256): %w", ErrInvalidInput)
	}
	// check if all ProductID are in menu
	menuItems, err := s.menu.GetMenu()
	if err != nil {
		return order, err
	}

	needs := make(map[string]float64) // ingredientID -> quantity

	// save all needed ingredients in map 'needs'
	for _, orderItem := range order.Items {
		i := existsMenu(menuItems, orderItem.ProductID) // check if in menu
		if i == -1 {
			return order, fmt.Errorf("couldn't find menu item with id %s: %w", orderItem.ProductID, ErrItemNotFound)
		}

		for _, ingr := range menuItems[i].Ingredients {
			// prohodim po vsem ingr dlya kazhdogo item and vyschityvaem kolvo ingrs
			if _, ok := needs[ingr.IngredientID]; ok {
				needs[ingr.IngredientID] = needs[ingr.IngredientID] + ingr.Quantity*float64(orderItem.Quantity)
			} else {
				needs[ingr.IngredientID] = ingr.Quantity * float64(orderItem.Quantity)
			}
		}
	}

	// check if all ingredients are enough
	inventory, err := s.inventory.GetInventory()
	if err != nil {
		return order, err
	}
	for ingrdID, qnt := range needs {
		i := existsInventory(inventory, ingrdID)
		if i == -1 {
			return order, fmt.Errorf("couldn't find inventory item with id %s: %w", ingrdID, ErrItemNotFound)
		}
		if qnt > inventory[i].Quantity {
			return order, fmt.Errorf("not enought of ingredient %s in inventory: %w", ingrdID, ErrNotEnough)
		}
	}

	// inventory substractions
	var updatedInventory []models.InventoryItem
	for i, invItem := range inventory {
		if qnt, exists := needs[invItem.IngredientID]; exists {
			inventory[i].Quantity -= qnt
			updatedInventory = append(updatedInventory, inventory[i])
			_, err = s.inventory.UpdateInventoryItem(inventory[i].IngredientID, inventory[i])
			if err != nil {
				return order, err
			}
		}
	}

	err = s.orderDal.PostOrder(order)
	if err != nil {
		return order, err
	}
	return order, nil
}

func existsInventory(inventory []models.InventoryItem, id string) int {
	for i, item := range inventory {
		if item.IngredientID == id {
			return i
		}
	}
	return -1
}

func existsMenu(menuItems []models.MenuItem, id string) int {
	for i, item := range menuItems {
		if item.ID == id {
			return i
		}
	}
	return -1
}

func (s *OrderServiceImpl) GetOrders() ([]models.Order, error) {
	return s.orderDal.GetOrders()
}

func (s *OrderServiceImpl) GetOrder(id string) (models.Order, error) {
	return s.orderDal.GetOrder(id)
}

func (s *OrderServiceImpl) UpdateOrder(id string, neworder models.Order) (models.Order, error) {
	// check fields
	neworder.CustomerName = strings.TrimSpace(neworder.CustomerName)
	neworder.ID = strings.TrimSpace(neworder.ID)
	if neworder.ID == "" {
		neworder.ID = id
	} else {
		if id != neworder.ID {
			return neworder, fmt.Errorf("mismatch between given id and order: %w", ErrInvalidInput)
		}
	}

	// check order items
	if len(neworder.Items) == 0 || len(neworder.Items) > 200 {
		return neworder, fmt.Errorf("number of order items must be not greater tahan 200 and not less than 1:%w", ErrInvalidInput)
	}

	menuItems, err := s.menu.GetMenu()
	if err != nil {
		return neworder, err
	}

	// check input fields
	for _, item := range neworder.Items {
		if item.Quantity >= 100 {
			return neworder, fmt.Errorf("cannot get more than 100 units of each item in one order:%w", ErrItemFields)
		}
		item.ProductID = strings.TrimSpace(item.ProductID)
		if item.ProductID == "" {
			return neworder, fmt.Errorf("no productID for an order item: %w", ErrEmptyField)
		}
		if item.Quantity < 1 {
			return neworder, fmt.Errorf("invalid order: %w", ErrNegativeOrder)
		}
	}

	orders, err := s.orderDal.GetOrders()
	if err != nil {
		return neworder, err
	}

	found := false
	old := -1
	for i := range orders {
		if orders[i].ID == neworder.ID {
			old = i
			found = true
			break
		}
	}

	if !found {
		return neworder, fmt.Errorf("couldn't update order with id %s: %w", neworder.ID, dal.ErrOrderNotFound)
	}

	if orders[old].Status == "closed" {
		return neworder, fmt.Errorf("cannot update order: %w", ErrAlreadyClosed)
	}

	if neworder.CustomerName == "" {
		neworder.CustomerName = orders[old].CustomerName
	}
	if len(neworder.CustomerName) > 256 {
		return neworder, fmt.Errorf("customer name length is too long (max 256): %w", ErrInvalidInput)
	}

	neworder.Status = orders[old].Status
	neworder.CreatedAt = orders[old].CreatedAt

	// VOSVRAT INGREDIENTOV
	needs := make(map[string]float64)
	oldOrder := orders[old]
	// calc OldOrder ingredient needs in Negative (since its returning)
	for _, item := range oldOrder.Items {
		i := existsMenu(menuItems, item.ProductID)
		if i == -1 {
			return neworder, fmt.Errorf("couldn't find menu item with id %s: %w", item.ProductID, ErrItemNotFound)
		}

		for _, ingr := range menuItems[i].Ingredients {
			// prohodim po vsem ingr dlya kazhdogo item and vyschityvaem kolvo ingrs
			if _, ok := needs[ingr.IngredientID]; ok {
				needs[ingr.IngredientID] = needs[ingr.IngredientID] - ingr.Quantity*float64(item.Quantity)
			} else {
				needs[ingr.IngredientID] = -ingr.Quantity * float64(item.Quantity)
			}
		}
	}
	// calc NewOrder ingr needs Positive
	for _, item := range neworder.Items {
		i := existsMenu(menuItems, item.ProductID)
		if i == -1 {
			return neworder, fmt.Errorf("couldn't find menu item with id %s: %w", item.ProductID, ErrItemNotFound)
		}

		for _, ingr := range menuItems[i].Ingredients {
			if _, ok := needs[ingr.IngredientID]; ok {
				needs[ingr.IngredientID] = needs[ingr.IngredientID] + ingr.Quantity*float64(item.Quantity)
			} else {
				needs[ingr.IngredientID] = ingr.Quantity * float64(item.Quantity)
			}
		}
	}

	// fmt.Println(models)
	// -> now we have map[id]quantity called needs: if -, needs to return to inventory, + has to take more from inventory

	// Update inventory ingredients by needs
	inventory, err := s.inventory.GetInventory()
	if err != nil {
		return neworder, err
	}
	//	check if all ingredients are enough
	for ingrdID, qnt := range needs {
		i := existsInventory(inventory, ingrdID)
		if i == -1 {
			return neworder, fmt.Errorf("couldn't find inventory item with id %s: %w", ingrdID, ErrItemNotFound)
		}
		if qnt > inventory[i].Quantity {
			return neworder, fmt.Errorf("not enought of ingredient %s in inventory: %w", ingrdID, ErrNotEnough)
		}
	}

	// inventory substractions
	var updatedInventory []models.InventoryItem
	for i, invItem := range inventory {
		if qnt, exists := needs[invItem.IngredientID]; exists {
			inventory[i].Quantity -= qnt
			updatedInventory = append(updatedInventory, inventory[i])
			_, err = s.inventory.UpdateInventoryItem(inventory[i].IngredientID, inventory[i])
			if err != nil {
				return neworder, err
			}
		}
	}

	// write updated
	orders[old] = neworder
	err = s.orderDal.UpdateOrders(orders)
	if err != nil {
		return neworder, err
	}
	return neworder, nil
}

func (s *OrderServiceImpl) DeleteOrder(id string) error {
	order, err := s.orderDal.GetOrder(id)
	if err != nil {
		return fmt.Errorf("couldn't get order for deleting it: %w", err)
	}

	if order.Status == "open" {
		// get menu first
		menu, err := s.menu.GetMenu()
		if err != nil {
			return fmt.Errorf("couldn't get menu to return ingridients of order:%w", err)
		}

		// get inventory
		inventory, err := s.inventory.GetInventory()
		if err != nil {
			return fmt.Errorf("couldn't get inventory for returning ingridients of order:%w", err)
		}

		// store ingridients ingId -> models.InventoryItem
		invMap := make(map[string]models.InventoryItem)
		for i := range inventory {
			item := inventory[i]
			invMap[item.IngredientID] = item
		}

		for _, orderItem := range order.Items {
			for _, menuItem := range menu {
				if menuItem.ID == orderItem.ProductID {
					for _, ingr := range menuItem.Ingredients {
						if invItem, exists := invMap[ingr.IngredientID]; exists {
							// check how many ingridients we need
							invItem.Quantity += ingr.Quantity * float64(orderItem.Quantity)

							// then update inventory
							_, err := s.inventory.UpdateInventoryItem(invItem.IngredientID, invItem)
							if err != nil {
								return fmt.Errorf("couldn't restore inventory for ingredient %s: %v", invItem.IngredientID, err)
							}

						} else {
							return fmt.Errorf("couldn't restore inventory for ingredient %s: %v", invItem.IngredientID, ErrItemNotFound)
						}
					}
				}
			}
		}

	}

	return s.orderDal.DeleteOrder(id)
}

func (s *OrderServiceImpl) CloseOrder(id string) error {
	order, err := s.GetOrder(id)
	if err != nil {
		return fmt.Errorf("couldn't get order:%w", err)
	}
	if order.Status == "closed" {
		return fmt.Errorf("couldn't close order:%w", ErrAlreadyClosed)
	}
	return s.orderDal.CloseOrder(id)
}

func (s *OrderServiceImpl) BatchProcessOrders(batchReq models.BatchOrdersRequest) (*models.BatchProcessResult, error) {
	if len(batchReq.Orders) == 0 {
		return nil, fmt.Errorf("no orders to process: %w", ErrEmptyOrder)
	}

	if len(batchReq.Orders) > 100 {
		return nil, fmt.Errorf("cannot process more than 100 orders at once: %w", ErrInvalidInput)
	}

	// Validate each order
	for i, order := range batchReq.Orders {
		order.CustomerName = strings.TrimSpace(order.CustomerName)
		if order.CustomerName == "" {
			return nil, fmt.Errorf("order %d has empty customer name: %w", i, ErrEmptyField)
		}

		if len(order.CustomerName) > 256 {
			return nil, fmt.Errorf("order %d customer name too long: %w", i, ErrInvalidInput)
		}

		if len(order.Items) == 0 || len(order.Items) > 200 {
			return nil, fmt.Errorf("order %d has invalid number of items: %w", i, ErrInvalidInput)
		}

		for j, item := range order.Items {
			item.MenuItemID = strings.TrimSpace(item.MenuItemID)
			if item.MenuItemID == "" {
				return nil, fmt.Errorf("order %d item %d has empty menu_item_id: %w", i, j, ErrEmptyField)
			}

			if item.Quantity < 1 || item.Quantity >= 100 {
				return nil, fmt.Errorf("order %d item %d has invalid quantity: %w", i, j, ErrNegativeOrder)
			}
		}
	}

	// Get menu and inventory
	menuItems, err := s.menu.GetMenu()
	if err != nil {
		return nil, fmt.Errorf("couldn't get menu: %w", err)
	}

	inventory, err := s.inventory.GetInventory()
	if err != nil {
		return nil, fmt.Errorf("couldn't get inventory: %w", err)
	}

	// Process orders in DAL (with transaction)
	return s.orderDal.BatchProcessOrders(batchReq.Orders, menuItems, inventory)
}
