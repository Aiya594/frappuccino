package dal

import (
	"database/sql"
	"fmt"
	"sync"

	"frappuccino/models"
)

type InventoryDalImpl struct {
	db *sql.DB
	mu sync.Mutex
}

func NewInventoryDal(db *sql.DB) *InventoryDalImpl {
	return &InventoryDalImpl{db: db}
}

type InventoryDal interface {
	PostInventoryItem(models.InventoryItem) error
	GetInventory() ([]models.InventoryItem, error)
	GetInventoryItem(id string) (models.InventoryItem, error)
	UpdateInventory(item models.InventoryItem) error
	DeleteInventoryItem(id string) error
	GetLeftOvers(sortBy string, page, pageSize int) (*models.LeftOversResult, error)
}

func (d *InventoryDalImpl) GetInventory() ([]models.InventoryItem, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	return d.GetInventoryUnLocked()
}

func (d *InventoryDalImpl) GetInventoryUnLocked() ([]models.InventoryItem, error) {
	var items []models.InventoryItem

	query := `SELECT * FROM inventory`
	rows, err := d.db.Query(query)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no data:%w", err)
		}
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		item := &models.InventoryItem{}
		if err := rows.Scan(&item.IngredientID, &item.Name, &item.Quantity, &item.Unit); err != nil {
			return nil, fmt.Errorf("error retrieving data:%w ", err)
		}
		items = append(items, *item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

func (d *InventoryDalImpl) PostInventoryItem(newItem models.InventoryItem) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	tx, err := d.db.Begin()
	if err != nil {
		return fmt.Errorf("couldn't post item:%w", err)
	}

	query := `INSERT INTO inventory(ingr_id,name,quantity,unit) VALUES($1,$2,$3,$4)`
	_, err = tx.Exec(query, newItem.IngredientID, newItem.Name, newItem.Quantity, newItem.Unit)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("couldn't insert:%w", err)
	}

	_, err = tx.Exec(`INSERT INTO inventory_transaction(ingr_id, quantity_changed) VALUES ($1,$2)`,
		newItem.IngredientID, newItem.Quantity)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("couldn't insert details in inventory_transaction:%w", err)
	}

	return tx.Commit()
}

func (d *InventoryDalImpl) GetInventoryItem(id string) (models.InventoryItem, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var item models.InventoryItem

	query := `SELECT ingr_id, name,quantity,unit FROM inventory WHERE ingr_id=$1`

	row, err := d.db.Query(query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return item, fmt.Errorf("no data:%w", err)
		}
		return item, err
	}
	defer row.Close()

	if row.Next() { // return bool
		err = row.Scan(&item.IngredientID, &item.Name, &item.Quantity, &item.Unit)
		if err != nil {
			return item, err
		}
	} else {
		return item, fmt.Errorf("inventory item wasn't found in data: %w", ErrItemNotFound)
	}

	return item, nil
}

// gets ready items and just writes them ot JSON file
func (d *InventoryDalImpl) UpdateInventory(item models.InventoryItem) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	tx, err := d.db.Begin()
	if err != nil {
		return fmt.Errorf("could'nt update inventory item:%w", err)
	}

	var oldItemQuantity float64
	err = tx.QueryRow(`SELECT quantity FROM inventory WHERE ingr_id=$1`, item.IngredientID).Scan(&oldItemQuantity)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("could'nt get inventory item with id=%s:%w", item.IngredientID, err)
	}

	_, err = tx.Exec(`UPDATE inventory SET name=$1, quantity=$2, unit=$3 WHERE ingr_id=$4`,
		item.Name, item.Quantity, item.Unit, item.IngredientID)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("could'nt update inventory item with id=%s:%w", item.IngredientID, err)
	}

	changed_qnt := oldItemQuantity - item.Quantity

	_, err = tx.Exec(`UPDATE inventory_transaction SET quantity_changed=$1 WHERE ingr_id=$2`, changed_qnt, item.IngredientID)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("could'nt update inventory_transaction table for item with id=%s:%w", item.IngredientID, err)
	}

	return tx.Commit()
}

func (d *InventoryDalImpl) DeleteInventoryItem(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	query := `DELETE FROM inventory WHERE ingr_id=$1`

	tx, err := d.db.Begin()
	if err != nil {
		return err
	}

	// first check if this ingredient is used in any menu items
	var count int
	err = tx.QueryRow("SELECT COUNT(*) FROM menu_item_ingredients WHERE ingr_id = $1", id).Scan(&count)
	if err != nil {
		tx.Rollback()
		return err
	}

	if count > 0 {
		tx.Rollback()
		return fmt.Errorf("couldn't delete:%w", ErrItemInUse)
	}

	// delete the item
	_, err = tx.Exec(query, id)
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

func (d *InventoryDalImpl) GetLeftOvers(sortBy string, page, pageSize int) (*models.LeftOversResult, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	// Count total items
	var totalItems int
	err := d.db.QueryRow(`SELECT COUNT(*) FROM inventory`).Scan(&totalItems)
	if err != nil {
		return nil, fmt.Errorf("error counting inventory items: %w", err)
	}

	totalPages := (totalItems + pageSize - 1) / pageSize
	offset := (page - 1) * pageSize

	// Build query with sorting
	query := `
		SELECT i.name, i.quantity, mi.price
		FROM inventory i
		LEFT JOIN menu_item_ingredients mii ON i.ingr_id = mii.ingr_id
		LEFT JOIN menu_items mi ON mii.item_id = mi.item_id`

	if sortBy == "price" {
		query += ` ORDER BY mi.price DESC`
	} else if sortBy == "quantity" {
		query += ` ORDER BY i.quantity DESC`
	}

	query += ` LIMIT $1 OFFSET $2`

	rows, err := d.db.Query(query, pageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("error querying leftovers: %w", err)
	}
	defer rows.Close()

	var items []models.LeftOverItem
	for rows.Next() {
		var item models.LeftOverItem
		var price sql.NullFloat64
		if err := rows.Scan(&item.Name, &item.Quantity, &price); err != nil {
			return nil, fmt.Errorf("error scanning leftover item: %w", err)
		}
		if price.Valid {
			item.Price = price.Float64
		}
		items = append(items, item)
	}

	result := &models.LeftOversResult{
		CurrentPage: page,
		HasNextPage: page < totalPages,
		PageSize:    pageSize,
		TotalPages:  totalPages,
		Data:        items,
	}

	return result, nil
}
