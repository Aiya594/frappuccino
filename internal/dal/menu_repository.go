package dal

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"hot-coffee/models"
)

type MenuDalImpl struct {
	dbMn     *sql.DB
	jsonPath string
	mu       sync.Mutex
}

func NewMenuDal(baseDir string) *MenuDalImpl {
	return &MenuDalImpl{jsonPath: filepath.Join(baseDir, "menu_items.json")}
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
	// if the file exists check
	file, err := os.OpenFile(m.jsonPath, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, fmt.Errorf("coundn't open menu.json: %w", ErrInternalError)
	}

	bytes, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("coundn't read menu.json: %w", ErrInternalError)
	}
	defer file.Close()
	if len(bytes) == 0 {
		return nil, nil
	}

	var items []models.MenuItem

	// decoding json
	err = json.Unmarshal(bytes, &items)
	if err != nil {
		return nil, fmt.Errorf("coundn't unmarshal menu.json: %w", ErrInternalError)
	}

	return items, nil
}

// add new menu item
func (m *MenuDalImpl) PostMenuItem(item models.MenuItem) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	items, err := m.GetMenuUnLocked()
	if err != nil {
		return err
	}

	items = append(items, item)

	bytes, err := json.MarshalIndent(items, "", " ")
	if err != nil {
		return fmt.Errorf("coundn't marshal new menu item: %w", ErrInternalError)
	}

	err = os.WriteFile(m.jsonPath, bytes, 0o644)
	if err != nil {
		return fmt.Errorf("coundn't write new menu item: %w", ErrInternalError)
	}

	return nil
}

// Retrieve a specific menu item.
func (m *MenuDalImpl) GetMenuItem(id string) (models.MenuItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var resultItem models.MenuItem

	items, err := m.GetMenuUnLocked()
	if err != nil {
		return resultItem, err
	}

	for _, item := range items {
		if item.ID == id {
			return item, nil
		}
	}

	return resultItem, fmt.Errorf("menu item wasn't found in menu.json: %w", ErrMenuItemNotFound)
}

// Delete a menu item.
func (m *MenuDalImpl) DeleteMenuItem(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	items, err := m.GetMenuUnLocked()
	if err != nil {
		return err
	}

	found := false
	updated := []models.MenuItem{}
	for _, item := range items {
		if item.ID != id {
			updated = append(updated, item)
		} else {
			found = true
		}
	}

	if !found {
		return fmt.Errorf("menu item wasn't found in menu.json: %w", ErrMenuItemNotFound)
	}

	bytes, err := json.MarshalIndent(updated, "", " ")
	if err != nil {
		return fmt.Errorf("coundn't marshal menu items: %w", ErrInternalError)
	}

	err = os.WriteFile(m.jsonPath, bytes, 0o644)
	if err != nil {
		return fmt.Errorf("coundn't delete menu item: %w", ErrInternalError)
	}

	return nil
}

func (m *MenuDalImpl) UpdateMenuItem(newItem models.MenuItem) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	items, err := m.GetMenuUnLocked()
	if err != nil {
		return err
	}

	found := false
	for i, item := range items {
		if item.ID == newItem.ID {
			found = true
			items[i] = newItem
		}
	}
	if !found {
		return fmt.Errorf("menu item wasn't found in menu.json: %w", ErrMenuItemNotFound)
	}

	bytes, err := json.MarshalIndent(items, "", " ")
	if err != nil {
		return fmt.Errorf("coundn't marshal updated menu item: %w", ErrInternalError)
	}

	err = os.WriteFile(m.jsonPath, bytes, 0o644)
	if err != nil {
		return fmt.Errorf("coundn't write updated menu item to menu.json: %w", ErrInternalError)
	}

	return nil
}
