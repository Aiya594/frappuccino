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

type MenuDalImpl struct {
	db *sql.DB
	mu sync.Mutex
}

func NewMenuDal(db *sql.DB) *MenuDalImpl {
	return &MenuDalImpl{db: db}
}

type MenuDal interface {
	GetMenu() ([]models.MenuItem, error)
	PostMenuItem(item models.MenuItem) error
	DeleteMenuItem(id string) error
	GetMenuItem(id string) (models.MenuItem, error)
	UpdateMenuItem(newItem models.MenuItem) error
	GetMenuUnLocked() ([]models.MenuItem, error)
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

	rows, err := m.db.Query(query)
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
			return nil, fmt.Errorf("couldn't scan item:%w", err)
		}

		qr := `SELECT ingr_id, quantity FROM menu_item_ingredients WHERE item_id=$1`
		rw, err := m.db.Query(qr, item.ID)
		if err != nil {
			if err == sql.ErrNoRows {
				return nil, fmt.Errorf("no data:%w", err)
			}
			return nil, fmt.Errorf("error retrieving data:%w ", err)
		}
		defer rw.Close()

		for rw.Next() {
			ingr := &models.MenuItemIngredient{}
			if err := rw.Scan(&ingr.IngredientID, &ingr.Quantity); err != nil {
				return nil, err
			}
			item.Ingredients = append(item.Ingredients, *ingr)
		}
		if len(item.Ingredients) == 0 {
			item.Ingredients = []models.MenuItemIngredient{}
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

	tx, err := m.db.Begin()
	if err != nil {
		return fmt.Errorf("couldn't post item:%w", err)
	}

	query := `INSERT INTO menu_items (item_id, name, price, description, created_at)
	VALUES($1,$2,$3,$4,$5) `
	tm := time.Now()

	_, err = tx.Exec(query, item.ID, item.Name, item.Price, item.Description, tm)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("couldn't insert:%w", err)
	}

	qr := `INSERT INTO menu_item_ingredients (ingr_id, item_id, quantity)
	VALUES($1,$2,$3)`
	for _, ingr := range item.Ingredients {
		_, err = tx.Exec(qr, ingr.IngredientID, item.ID, ingr.Quantity)
		if err != nil {
			var pqErr *pq.Error
			if errors.As(err, &pqErr) {
				if pqErr.Code == "23505" {
					// duplicate key (unique constraint violation)
					tx.Rollback()
					return fmt.Errorf("couldn't insert menu item details:%w", ErrDuplicate)
				}
			}
			tx.Rollback()
			return fmt.Errorf("couldn't insert, probably ingredient with id=%s does not exist:%w", ingr.IngredientID, err)
		}
	}

	old_price := 0
	_, err = tx.Exec(`INSERT INTO price_history(item_id,old_price,new_price) VALUES ($1,$2,$3)`, item.ID, old_price, item.Price)
	if err != nil {

		tx.Rollback()
		return fmt.Errorf("couldn't insert detail into price_history:%w", err)
	}

	return tx.Commit()
}

// Retrieve a specific menu item.
func (m *MenuDalImpl) GetMenuItem(id string) (models.MenuItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	item := &models.MenuItem{}

	query := `SELECT item_id,name,description,price FROM menu_items WHERE item_id=$1`
	row, err := m.db.Query(query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return *item, fmt.Errorf("no data:%w", err)
		}
		return *item, err
	}
	defer row.Close()

	if row.Next() {
		if err := row.Scan(&item.ID, &item.Name, &item.Description, &item.Price); err != nil {
			return *item, fmt.Errorf("couldn't scan item:%w", err)
		}

		qr := `SELECT ingr_id, quantity from menu_item_ingredients WHERE item_id=$1`
		rw, err := m.db.Query(qr, item.ID)
		if err != nil {
			if err == sql.ErrNoRows {
				return *item, fmt.Errorf("no data:%w", err)
			}
			return *item, fmt.Errorf("error retrieving data:%w ", err)
		}
		defer rw.Close()

		for rw.Next() {
			ingr := &models.MenuItemIngredient{}
			if err := rw.Scan(&ingr.IngredientID, &ingr.Quantity); err != nil {
				return *item, err
			}
			item.Ingredients = append(item.Ingredients, *ingr)
		}
	} else {
		return *item, fmt.Errorf("menu item wasn't found in data: %w", ErrItemNotFound)
	}

	return *item, nil
}

func (m *MenuDalImpl) UpdateMenuItem(newItem models.MenuItem) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	tx, err := m.db.Begin()
	if err != nil {
		return fmt.Errorf("could'nt update menu item:%w", err)
	}

	// oldItem := &models.MenuItem{}
	var oldPrice float64
	err = tx.QueryRow(`SELECT price FROM menu_items WHERE item_id=$1`, newItem.ID).Scan(&oldPrice)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("couldn't scan price of item:%w", err)
	}

	// oldPrice := oldItem.Price
	if newItem.Price != oldPrice {
		_, err = tx.Exec(`UPDATE price_history SET old_price=$1, new_price=$2 WHERE item_id=$3`, oldPrice, newItem.Price, newItem.ID)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("couldn't update price_history:%w", err)
		}
	}

	query := `UPDATE menu_items SET name=$1, price=$2, description=$3 WHERE item_id=$4`

	// first updatign existing
	_, err = tx.Exec(query, newItem.Name, newItem.Price, newItem.Description, newItem.ID)
	if err != nil {
		tx.Rollback()
		return err
	}

	// deleting ingridients
	_, err = tx.Exec(`DELETE FROM menu_item_ingredients WHERE item_id=$1`, newItem.ID)
	if err != nil {
		tx.Rollback()
		return err
	}

	// then inserting updated
	qr := `INSERT INTO menu_item_ingredients(item_id, ingr_id, quantity) VALUES ($1, $2, $3)`
	for _, ingr := range newItem.Ingredients {
		_, err = tx.Exec(qr, newItem.ID, ingr.IngredientID, ingr.Quantity)
		if err != nil {
			var pqErr *pq.Error
			if errors.As(err, &pqErr) {
				if pqErr.Code == "23505" {
					// duplicate key (unique constraint violation)
					tx.Rollback()
					return fmt.Errorf("couldn't insert menu item details:%w", ErrDuplicate)
				}
			}
			tx.Rollback()
			return fmt.Errorf("couldn't insert, probably ingredient with id=%s does not exist:%w", ingr.IngredientID, err)
		}
	}

	return tx.Commit()
}

// Delete a menu item.
func (m *MenuDalImpl) DeleteMenuItem(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	tx, err := m.db.Begin()
	if err != nil {
		return fmt.Errorf("couldn't delete menu_item with id=%s:%w", id, err)
	}
	var count int
	err = tx.QueryRow(`SELECT COUNT(*) FROM order_items WHERE item_id=$1`, id).Scan(&count)
	if err != nil {
		tx.Rollback()
		return err
	}

	if count > 0 {
		tx.Rollback()
		return fmt.Errorf("couldn't delete:%w", ErrItemInUse)
	}

	_, err = tx.Exec(`DELETE FROM menu_items WHERE item_id=$1`, id)
	if err != nil {
		return fmt.Errorf("couldn't delete menu_item with id=%s:%w", id, err)
	}

	return nil
}
