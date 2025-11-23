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

type InventoryDalImpl struct {
	dbInv    *sql.DB
	jsonPath string
	mu       sync.Mutex
}

func NewInventoryDal(baseDir string) *InventoryDalImpl {
	return &InventoryDalImpl{jsonPath: filepath.Join(baseDir, "inventory.json")}
}

type InventoryDal interface {
	PostInventoryItem(models.InventoryItem) error
	GetInventory() ([]models.InventoryItem, error)
	GetInventoryItem(id string) (models.InventoryItem, error)
	UpdateInventory(items []models.InventoryItem) error
	DeleteInventoryItem(id string) error
}

func (d *InventoryDalImpl) GetInventory() ([]models.InventoryItem, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	return d.GetInventoryUnLocked()
}

func (d *InventoryDalImpl) GetInventoryUnLocked() ([]models.InventoryItem, error) {
	// check existence
	jsonFile, err := os.OpenFile(d.jsonPath, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, fmt.Errorf("couldn't open inventory.json: %w", ErrInternalError)
	}
	// read json file
	bytes, err := io.ReadAll(jsonFile)
	defer jsonFile.Close()
	if err != nil {
		return nil, fmt.Errorf("couldn't read inventory.json: %w", ErrInternalError)
	}

	var items []models.InventoryItem

	if len(bytes) == 0 {
		return items, nil
	}

	err = json.Unmarshal(bytes, &items)
	if err != nil {
		return nil, fmt.Errorf("couldn't unmarshal inventory.json: %w", ErrInternalError)
	}

	return items, nil
}

func (d *InventoryDalImpl) PostInventoryItem(newItem models.InventoryItem) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	items, err := d.GetInventoryUnLocked()
	if err != nil {
		return err
	}
	items = append(items, newItem)
	data, err := json.MarshalIndent(items, "", " ")
	if err != nil {
		return fmt.Errorf("couldn't marshal new item: %w", ErrInternalError)
	}
	if err = os.WriteFile(d.jsonPath, data, 0o644); err != nil {
		return fmt.Errorf("coundn't write new inventory item: %w", ErrInternalError)
	}
	return nil
}

func (d *InventoryDalImpl) GetInventoryItem(id string) (models.InventoryItem, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var res models.InventoryItem

	items, err := d.GetInventoryUnLocked()
	if err != nil {
		return res, err
	}

	for _, item := range items {
		if item.IngredientID == id {
			return item, nil
		}
	}

	return res, fmt.Errorf("inventory item wasn't found in inventory.json: %w", ErrIngredientNotFound)
}

// gets ready items and just writes them ot JSON file
func (d *InventoryDalImpl) UpdateInventory(items []models.InventoryItem) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	// make json format
	data, err := json.MarshalIndent(items, "", " ")
	if err != nil {
		return fmt.Errorf("couldn't marshal items: %w", ErrInternalError)
	}

	// write
	if err = os.WriteFile(d.jsonPath, data, 0o644); err != nil {
		return fmt.Errorf("couldn't write to inventory.json: %w", ErrInternalError)
	}

	return nil
}

func (d *InventoryDalImpl) DeleteInventoryItem(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	items, err := d.GetInventoryUnLocked()
	if err != nil {
		return err
	}

	found := false

	var newItems []models.InventoryItem

	for _, item := range items {
		if item.IngredientID != id {
			newItems = append(newItems, item)
		} else {
			found = true
		}
	}

	if !found {
		return fmt.Errorf("inventory item wasn't found in inventory.json: %w", ErrIngredientNotFound)
	}

	// make json format
	data, err := json.MarshalIndent(newItems, "", " ")
	if err != nil {
		return fmt.Errorf("couldn't marshal items: %w", ErrInternalError)
	}

	// write
	if err = os.WriteFile(d.jsonPath, data, 0o644); err != nil {
		return fmt.Errorf("couldn't write to inventory.json: %w", ErrInternalError)
	}

	return nil
}
