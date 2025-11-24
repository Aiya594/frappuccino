package dal

import (
	"database/sql"
	"fmt"
	"hot-coffee/models"
	"sync"
)

type InventoryDalImpl struct {
	dbInv *sql.DB
	mu    sync.Mutex
}

func NewInventoryDal(db *sql.DB) *InventoryDalImpl {
	return &InventoryDalImpl{dbInv: db}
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
	var items []models.InventoryItem

	query := `SELECT * FROM inventory`
	rows, err := d.dbInv.Query(query)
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
	// items, err := d.GetInventoryUnLocked()
	// if err != nil {
	// 	return err
	// }
	// items = append(items, newItem)
	// data, err := json.MarshalIndent(items, "", " ")
	// if err != nil {
	// 	return fmt.Errorf("couldn't marshal new item: %w", ErrInternalError)
	// }
	// if err = os.WriteFile(d.jsonPath, data, 0o644); err != nil {
	// 	return fmt.Errorf("coundn't write new inventory item: %w", ErrInternalError)
	// }
	return nil
}

func (d *InventoryDalImpl) GetInventoryItem(id string) (models.InventoryItem, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var item models.InventoryItem

	query := `SELECT ingr_id, name,quantity,unit FROM inventory WHERE ingr_id=$1`

	row, err := d.dbInv.Query(query)
	if err != nil {
		if err == sql.ErrNoRows {
			return item, fmt.Errorf("no data:%w", err)
		}
		return item, err
	}
	defer row.Close()

	if row.Next() { //return bool
		err = row.Scan(&item.IngredientID, &item.Name, &item.Quantity, &item.Unit)
		if err != nil {
			return item, err
		}
	} else {
		return item, fmt.Errorf("inventory item wasn't found in inventory.json: %w", ErrIngredientNotFound)
	}

	return item, nil
}

// gets ready items and just writes them ot JSON file
func (d *InventoryDalImpl) UpdateInventory(items []models.InventoryItem) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	// make json format
	// data, err := json.MarshalIndent(items, "", " ")
	// if err != nil {
	// 	return fmt.Errorf("couldn't marshal items: %w", ErrInternalError)
	// }

	// // write
	// if err = os.WriteFile(d.jsonPath, data, 0o644); err != nil {
	// 	return fmt.Errorf("couldn't write to inventory.json: %w", ErrInternalError)
	// }

	return nil
}

func (d *InventoryDalImpl) DeleteInventoryItem(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	query := `DELETE FROM inventory WHERE ingr_id=$1`

	tx, err := d.dbInv.Begin()
	if err != nil {
		return err
	}

	//first check if this ingredient is used in any menu items
	var count int
	err = tx.QueryRow("SELECT COUNT(*) FROM menu_item_ingredients WHERE inventory_id = $1", id).Scan(&count)
	if err != nil {
		tx.Rollback()
		return err
	}

	if count > 0 {
		tx.Rollback()
		return fmt.Errorf("couldn't delete:%w", ErrItemInUse)
	}

	//delete the item
	_, err = tx.Exec(query, id)
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}
