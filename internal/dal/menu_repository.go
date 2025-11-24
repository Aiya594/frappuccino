package dal

import (
	"database/sql"
	"fmt"
	"hot-coffee/models"
	"sync"
)

type MenuDalImpl struct {
	dbMn *sql.DB
	mu   sync.Mutex
}

func NewMenuDal(db *sql.DB) *MenuDalImpl {
	return &MenuDalImpl{dbMn: db}
}

type MenuDal interface {
	GetMenu() ([]models.MenuItem, error)
	PostMenuItem(item models.MenuItem) error
	DeleteMenuItem(id string) error
	GetMenuItem(id string) (models.MenuItem, error)
	UpdateMenuItem(newItem models.MenuItem) error
}

// Retrieve all menu items.
func (m *MenuDalImpl) GetMenu() ([]models.MenuItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.GetMenuUnLocked()
}

func (m *MenuDalImpl) GetMenuUnLocked() ([]models.MenuItem, error) {
	var items []models.MenuItem

	query := `SELECT mi.item_id, mi.name, mi.description, mi.price FROM menu_items mi`

	rows, err := m.dbMn.Query(query)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no data:%w", err)
		}
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		item := &models.MenuItem{}
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price); err != nil {
			return nil, err
		}

		qr := `SELECT ingr_id, quantity from menu_item_ingredients WHERE item_id=$1`
		rw, err := m.dbMn.Query(qr, item.ID)
		if err != nil {
			if err == sql.ErrNoRows {
				return nil, fmt.Errorf("no data:%w", err)
			}
			return nil, fmt.Errorf("error retrieving data:%w ", err)
		}

		for rw.Next() {
			ingr := &models.MenuItemIngredient{}
			if err := rw.Scan(&ingr.IngredientID, &ingr.Quantity); err != nil {
				return nil, err
			}
			item.Ingredients = append(item.Ingredients, *ingr)
		}

		items = append(items, *item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

// add new menu item
func (m *MenuDalImpl) PostMenuItem(item models.MenuItem) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	// items, err := m.GetMenuUnLocked()
	// if err != nil {
	// 	return err
	// }

	// items = append(items, item)

	// bytes, err := json.MarshalIndent(items, "", " ")
	// if err != nil {
	// 	return fmt.Errorf("coundn't marshal new menu item: %w", ErrInternalError)
	// }

	// err = os.WriteFile(m.jsonPath, bytes, 0o644)
	// if err != nil {
	// 	return fmt.Errorf("coundn't write new menu item: %w", ErrInternalError)
	// }

	return nil
}

// Retrieve a specific menu item.
func (m *MenuDalImpl) GetMenuItem(id string) (models.MenuItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var item models.MenuItem

	query := `SELECT item_id,name,description,price FROM menu_items WHERE item_id=$1`
	row, err := m.dbMn.Query(query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return item, fmt.Errorf("no data:%w", err)
		}
		return item, err
	}
	defer row.Close()

	if row.Next() {

		qr := `SELECT ingr_id, quantity from menu_item_ingredients WHERE item_id=$1`
		rw, err := m.dbMn.Query(qr, item.ID)
		if err != nil {
			if err == sql.ErrNoRows {
				return item, fmt.Errorf("no data:%w", err)
			}
			return item, fmt.Errorf("error retrieving data:%w ", err)
		}

		for rw.Next() {
			ingr := &models.MenuItemIngredient{}
			if err := rw.Scan(&ingr.IngredientID, &ingr.Quantity); err != nil {
				return item, err
			}
			item.Ingredients = append(item.Ingredients, *ingr)
		}
	} else {
		return item, fmt.Errorf("menu item wasn't found in inventory.json: %w", ErrIngredientNotFound)
	}

	return item, nil
}

// Delete a menu item.
func (m *MenuDalImpl) DeleteMenuItem(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	// 	items, err := m.GetMenuUnLocked()
	// 	if err != nil {
	// 		return err
	// 	}

	// 	found := false
	// 	updated := []models.MenuItem{}
	// 	for _, item := range items {
	// 		if item.ID != id {
	// 			updated = append(updated, item)
	// 		} else {
	// 			found = true
	// 		}
	// 	}

	// 	if !found {
	// 		return fmt.Errorf("menu item wasn't found in menu.json: %w", ErrMenuItemNotFound)
	// 	}

	// 	bytes, err := json.MarshalIndent(updated, "", " ")
	// 	if err != nil {
	// 		return fmt.Errorf("coundn't marshal menu items: %w", ErrInternalError)
	// 	}

	// 	err = os.WriteFile(m.jsonPath, bytes, 0o644)
	// 	if err != nil {
	// 		return fmt.Errorf("coundn't delete menu item: %w", ErrInternalError)
	// 	}

	// 	return nil
	// }

	// func (m *MenuDalImpl) UpdateMenuItem(newItem models.MenuItem) error {
	// 	m.mu.Lock()
	// 	defer m.mu.Unlock()
	// 	items, err := m.GetMenuUnLocked()
	// 	if err != nil {
	// 		return err
	// 	}

	// 	found := false
	// 	for i, item := range items {
	// 		if item.ID == newItem.ID {
	// 			found = true
	// 			items[i] = newItem
	// 		}
	// 	}
	// 	if !found {
	// 		return fmt.Errorf("menu item wasn't found in menu.json: %w", ErrMenuItemNotFound)
	// 	}

	// 	bytes, err := json.MarshalIndent(items, "", " ")
	// 	if err != nil {
	// 		return fmt.Errorf("coundn't marshal updated menu item: %w", ErrInternalError)
	// 	}

	// 	err = os.WriteFile(m.jsonPath, bytes, 0o644)
	// 	if err != nil {
	// 		return fmt.Errorf("coundn't write updated menu item to menu.json: %w", ErrInternalError)
	// 	}

	return nil
}
