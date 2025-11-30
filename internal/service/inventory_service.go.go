package service

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"frappuccino/internal/dal"
	"frappuccino/models"
)

var (
	ErrEmptyField          = errors.New("empty field")
	ErrNegativeValue       = errors.New("ingredient quantity cannot be negative")
	ErrDuplicateIngredient = errors.New("ingredient already exists")
)

type InventoryService interface {
	PostInventoryItem(models.InventoryItem) (models.InventoryItem, error)
	GetInventory() ([]models.InventoryItem, error)
	GetInventoryItem(id string) (models.InventoryItem, error)
	UpdateInventoryItem(id string, newItem models.InventoryItem) (models.InventoryItem, error)
	DeleteInventoryItem(id string) error
	UpdateInventoryAll(items []models.InventoryItem) error
	GetLeftOvers(sortBy string, page, pageSize int) (*models.LeftOversResult, error)
}

type InventoryServiceImpl struct {
	inventDal dal.InventoryDal
}

func NewInventoryService(inventDal dal.InventoryDal) *InventoryServiceImpl {
	return &InventoryServiceImpl{
		inventDal: inventDal,
	}
}

func (s *InventoryServiceImpl) GetInventory() ([]models.InventoryItem, error) {
	return s.inventDal.GetInventory()
}

func (s *InventoryServiceImpl) PostInventoryItem(newItem models.InventoryItem) (models.InventoryItem, error) {
	// trimming fields
	newItem.IngredientID = strings.TrimSpace(newItem.IngredientID)
	newItem.Name = strings.TrimSpace(newItem.Name)
	newItem.Unit = strings.TrimSpace(newItem.Unit)

	if len(newItem.IngredientID) > 256 || len(newItem.Name) > 256 || len(newItem.Unit) > 20 {
		return newItem, fmt.Errorf("the length of a field is too long: %w", ErrInvalidInput)
	}

	// check fields
	if newItem.Name == "" || newItem.Unit == "" {
		return newItem, fmt.Errorf("name and unit fields cannot be empty: %w", ErrItemFields)
	}

	if newItem.Quantity < 0 || newItem.Quantity > 1000000 {
		return newItem, fmt.Errorf("ingredient quantity allows a positive up to 1000000 (1mln): %w", ErrInvalidInput)
	}

	err := noEscapes(newItem.Name)
	if err != nil {
		return newItem, fmt.Errorf("%w: name field", err)
	}

	// check if ID was given for next block
	customID := true
	if newItem.IngredientID == "" {
		customID = false
		newID := strings.ToLower(newItem.Name)
		newID = strings.ReplaceAll(newID, " ", "_")
		newItem.IngredientID = newID
	} else {
		err = noEscapes(newItem.IngredientID)
		if err != nil {
			return newItem, fmt.Errorf("%w: id field", err)
		}
	}

	items, err := s.inventDal.GetInventory()
	if err != nil {
		return newItem, err
	}

	// checking OR generating uniq ID
	i := 1
	for true {
		newID := newItem.IngredientID
		if !customID {
			newID = newItem.IngredientID + strconv.Itoa(i)
		}
		duplicate := false
		for _, item := range items {
			if item.IngredientID == newID {
				duplicate = true
				break
			}
		}
		if duplicate {
			if customID {
				return newItem, fmt.Errorf("duplicate id: %w", ErrDuplicateIngredient)
			}
			i++
			continue
		}
		newItem.IngredientID = newID
		break
	}

	return newItem, s.inventDal.PostInventoryItem(newItem)
}

func (s *InventoryServiceImpl) GetInventoryItem(id string) (models.InventoryItem, error) {
	return s.inventDal.GetInventoryItem(id)
}

func (s *InventoryServiceImpl) UpdateInventoryItem(id string, newItem models.InventoryItem) (models.InventoryItem, error) {
	newItem.IngredientID = strings.TrimSpace(newItem.IngredientID)
	if newItem.IngredientID != "" {
		if id != newItem.IngredientID {
			return newItem, fmt.Errorf("mismatch between request id and item id: %w", ErrItemId)
		}
	} else {
		newItem.IngredientID = id
	}

	newItem.Name = strings.TrimSpace(newItem.Name)
	newItem.Unit = strings.TrimSpace(newItem.Unit)

	if len(newItem.IngredientID) > 256 || len(newItem.Name) > 256 || len(newItem.Unit) > 20 {
		return newItem, fmt.Errorf("the length of a field is too long: %w", ErrInvalidInput)
	}
	oldItem, err := s.inventDal.GetInventoryItem(id)
	if err != nil {
		return newItem, err
	}
	// check fields
	if newItem.Name == "" {
		newItem.Name = oldItem.Name
	} else {
		err := noEscapes(newItem.Name)
		if err != nil {
			return newItem, fmt.Errorf("%w: name field", err)
		}
	}

	if newItem.Unit == "" {
		newItem.Unit = oldItem.Unit
	}

	if newItem.Quantity < 0 || newItem.Quantity > 1000000 {
		return newItem, fmt.Errorf("item quantity must be set between 0 and 1000000:%w", ErrItemFields)
	}

	items, err := s.inventDal.GetInventory()
	if err != nil {
		return newItem, err
	}

	found := false
	var updItem models.InventoryItem

	for i := range items {
		if items[i].IngredientID == newItem.IngredientID {
			// items[i] = newItem
			updItem = newItem
			found = true
		}
	}

	if !found {
		return newItem, fmt.Errorf("couldn't update ingredient with id %s: %w", newItem.IngredientID, dal.ErrItemNotFound)
	}

	// write updated
	return updItem, s.inventDal.UpdateInventory(updItem)
}

func (s *InventoryServiceImpl) DeleteInventoryItem(id string) error {
	return s.inventDal.DeleteInventoryItem(id)
}

func (s *InventoryServiceImpl) UpdateInventoryAll(items []models.InventoryItem) error {
	for _, item := range items {
		err := s.inventDal.UpdateInventory(item)
		if err != nil {
			return err
		}
	}
	return nil
}

func noEscapes(s string) error {
	for _, c := range s {
		if c < 0x20 || c == 0x7F || c == '\\' || c == '/' {
			return fmt.Errorf("%w: contains disallowed character %q", ErrInvalidInput, c)
		}
	}
	return nil
}

func (s *InventoryServiceImpl) GetLeftOvers(sortBy string, page, pageSize int) (*models.LeftOversResult, error) {
	sortBy = strings.TrimSpace(strings.ToLower(sortBy))
	
	if sortBy != "" && sortBy != "price" && sortBy != "quantity" {
		return nil, fmt.Errorf("invalid sortBy: must be 'price' or 'quantity': %w", ErrInvalidInput)
	}

	if page < 1 {
		page = 1
	}

	if pageSize < 1 {
		pageSize = 10
	}

	return s.inventDal.GetLeftOvers(sortBy, page, pageSize)
}
