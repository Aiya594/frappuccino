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
	ErrItemId        = errors.New("invalid id")
	ErrItemPrice     = errors.New("invalid price for item")
	ErrItemFields    = errors.New("invalid fields")
	ErrDuplicateItem = errors.New("item already exists")
)

type MenuService interface {
	GetMenu() ([]models.MenuItem, error)
	PostMenuItem(item models.MenuItem) (models.MenuItem, error)
	DeleteMenuItem(id string) error
	GetMenuItem(id string) (models.MenuItem, error)
	UpdateMenuItem(id string, newItem models.MenuItem) (models.MenuItem, error)
}

type MenuServiceImpl struct {
	menuDal dal.MenuDal
}

func NewMenuServiceImpl(menuDal dal.MenuDal) *MenuServiceImpl {
	return &MenuServiceImpl{
		menuDal: menuDal,
	}
}

func (s *MenuServiceImpl) GetMenu() ([]models.MenuItem, error) {
	return s.menuDal.GetMenu()
}

func (s *MenuServiceImpl) PostMenuItem(newItem models.MenuItem) (models.MenuItem, error) {
	if newItem.Price < 1 || newItem.Price > 2000000 {
		return newItem, fmt.Errorf("item price cannot be less than 0 and greater than 2000000:%w", ErrItemPrice)
	}
	newItem.ID = strings.TrimSpace(newItem.ID)
	newItem.Name = strings.TrimSpace(newItem.Name)
	newItem.Description = strings.TrimSpace(newItem.Description)

	if len(newItem.Name) > 256 || len(newItem.Description) > 256 {
		return newItem, fmt.Errorf("the length of a field is too long: %w", ErrInvalidInput)
	}

	if newItem.Name == "" {
		return newItem, fmt.Errorf("empty name: %w", ErrItemFields)
	}

	err := noEscapes(newItem.Name)
	if err != nil {
		return newItem, fmt.Errorf("%w: name field", err)
	}

	if newItem.Description == "" {
		return newItem, fmt.Errorf("empty description: %w", ErrItemFields)
	}

	if len(newItem.Ingredients) < 1 || len(newItem.Ingredients) > 100 {
		return newItem, fmt.Errorf("number of ingridients must be between 1 and 100:%w", ErrItemFields)
	}

	for _, ingr := range newItem.Ingredients {
		ingr.IngredientID = strings.TrimSpace(ingr.IngredientID)
		if ingr.IngredientID == "" {
			return newItem, fmt.Errorf("must have ingridient's id:%w", ErrItemFields)
		}
		if ingr.Quantity < 1 || ingr.Quantity > 100000 {
			return newItem, fmt.Errorf("ingredient's quantity must be greater than 0 and not greater than 100000:%w", ErrItemFields)
		}
	}

	// check if ID was given for next block
	customID := true
	if newItem.ID == "" {
		customID = false
		newID := strings.ToLower(newItem.Name)
		newID = strings.ReplaceAll(newID, " ", "_")
		newItem.ID = newID
	} else {
		err := noEscapes(newItem.ID)
		if err != nil {
			return newItem, fmt.Errorf("%w: id field", err)
		}
	}

	menu, err := s.menuDal.GetMenu()
	if err != nil {
		return newItem, err
	}

	// checking OR generating uniq ID
	i := 1
	for true {
		newID := newItem.ID
		if !customID {
			newID = newItem.ID + strconv.Itoa(i)
		}
		duplicate := false
		for _, item := range menu {
			if item.ID == newID {
				duplicate = true
				break
			}
		}
		if duplicate {
			if customID {
				return newItem, fmt.Errorf("duplicate id: %w", ErrDuplicateItem)
			}
			i++
			continue
		}
		newItem.ID = newID
		break
	}

	if len(newItem.ID) > 256 {
		return newItem, fmt.Errorf("the id length is too long: %w", ErrInvalidInput)
	}

	return newItem, s.menuDal.PostMenuItem(newItem)
}

func (s *MenuServiceImpl) DeleteMenuItem(id string) error {
	return s.menuDal.DeleteMenuItem(id)
}

func (s *MenuServiceImpl) GetMenuItem(id string) (models.MenuItem, error) {
	return s.menuDal.GetMenuItem(id)
}

func (s *MenuServiceImpl) UpdateMenuItem(id string, newItem models.MenuItem) (models.MenuItem, error) {
	if newItem.Price < 1 || newItem.Price > 2000000 {
		return newItem, fmt.Errorf("item price cannot be less than 0 and greater than 2000000:%w", ErrItemPrice)
	}

	newItem.ID = strings.TrimSpace(newItem.ID)
	if newItem.ID != "" {
		if id != newItem.ID {
			return newItem, fmt.Errorf("mismatch between given id and menu item id: %w", ErrItemId)
		}
	} else {
		newItem.ID = id
	}

	// check fields
	newItem.Name = strings.TrimSpace(newItem.Name)
	newItem.Description = strings.TrimSpace(newItem.Description)

	oldItem, err := s.menuDal.GetMenuItem(id)
	if err != nil {
		return newItem, err
	}

	if newItem.Name == "" {
		newItem.Name = oldItem.Name
	} else {
		err := noEscapes(newItem.Name)
		if err != nil {
			return newItem, fmt.Errorf("%w: name field", err)
		}
	}
	if newItem.Description == "" {
		newItem.Description = oldItem.Description
	}
	if len(newItem.Name) > 256 || len(newItem.Description) > 256 {
		return newItem, fmt.Errorf("the length of a field is too long: %w", ErrInvalidInput)
	}
	if len(newItem.Ingredients) < 1 || len(newItem.Ingredients) > 100 {
		return newItem, fmt.Errorf("number of ingridients must be between 1 and 100:%w", ErrItemFields)
	}
	for _, ingr := range newItem.Ingredients {
		ingr.IngredientID = strings.TrimSpace(ingr.IngredientID)
		if ingr.IngredientID == "" {
			return newItem, fmt.Errorf("must have ingridient's id:%w", ErrItemFields)
		}
		if ingr.Quantity < 1 || ingr.Quantity > 100000 {
			return newItem, fmt.Errorf("ingredient's quantity must be greater than 0 and not greater than 100000:%w", ErrItemFields)
		}
	}

	return newItem, s.menuDal.UpdateMenuItem(newItem)
}
