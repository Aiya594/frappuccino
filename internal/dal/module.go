package dal

import (
	"errors"
	"path/filepath"
	"sync"

	"hot-coffee/models"
)

type MenuDalImpl struct {
	jsonPath string
	mu       sync.Mutex
}

type InventoryDalImpl struct {
	jsonPath string
	mu       sync.Mutex
}

type OrderDalImpl struct {
	jsonPath string
	mu       sync.Mutex
}

func NewMenuDal(baseDir string) *MenuDalImpl {
	return &MenuDalImpl{jsonPath: filepath.Join(baseDir, "menu_items.json")}
}

func NewInventoryDal(baseDir string) *InventoryDalImpl {
	return &InventoryDalImpl{jsonPath: filepath.Join(baseDir, "inventory.json")}
}

func NewOrderDal(baseDir string) *OrderDalImpl {
	return &OrderDalImpl{jsonPath: filepath.Join(baseDir, "orders.json")}
}

type MenuDal interface {
	GetMenu() ([]models.MenuItem, error)
	PostMenuItem(item models.MenuItem) error
	DeleteMenuItem(id string) error
	GetMenuItem(id string) (models.MenuItem, error)
	UpdateMenuItem(newItem models.MenuItem) error
}

type OrderDal interface {
	PostOrder(models.Order) error
	GetOrders() ([]models.Order, error)
	GetOrder(id string) (models.Order, error)
	UpdateOrders([]models.Order) error
	DeleteOrder(id string) error
	CloseOrder(id string) error
}

type InventoryDal interface {
	PostInventoryItem(models.InventoryItem) error
	GetInventory() ([]models.InventoryItem, error)
	GetInventoryItem(id string) (models.InventoryItem, error)
	UpdateInventory(items []models.InventoryItem) error
	DeleteInventoryItem(id string) error
}

var (
	ErrInternalError      = errors.New("internal error")
	ErrIngredientNotFound = errors.New("ingredient not found")
	ErrInvalidRequest     = errors.New("invalid request")
	ErrMenuItemNotFound   = errors.New("menu item not found")
	ErrOrderNotFound      = errors.New("no such order")
)
