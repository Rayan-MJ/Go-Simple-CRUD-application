package repository

import (
	"crudappgo/api/sample/model"
	"database/sql"
	"errors"
)

type ItemRepository interface {
	GetAllItems() ([]model.Item, error)
	GetItemByID(id int) (model.Item, error)
	CreateItem(name string, price float64) error
	UpdateItem(id int, name string, price float64) error
	DeleteItem(id int) error
}

type SQLItemRepository struct {
	Database *sql.DB
}

func (r *SQLItemRepository) GetAllItems() ([]model.Item, error) {
	rows, err := r.Database.Query("SELECT id, name, price FROM items")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []model.Item
	for rows.Next() {
		var item model.Item
		if err := rows.Scan(&item.ID, &item.Name, &item.Price); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}
func (r *SQLItemRepository) GetItemByID(id int) (model.Item, error) {
	row := r.Database.QueryRow("SELECT id, name, price FROM items WHERE id = ?", id)
	var item model.Item
	if err := row.Scan(&item.ID, &item.Name, &item.Price); err != nil {
		return item, err
	}
	return item, nil
}
func (r *SQLItemRepository) CreateItem(name string, price float64) error {
	_, err := r.Database.Exec("INSERT INTO items (name, price) VALUES (?, ?)", name, price)
	return err
}
func (r *SQLItemRepository) UpdateItem(id int, name string, price float64) error {
	result, err := r.Database.Exec("UPDATE items SET name = ?, price = ? WHERE id = ?", name, price, id)
	if err != nil {
		return err
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return errors.New("item not found")
	}
	return nil
}
func (r *SQLItemRepository) DeleteItem(id int) error {
	result, err := r.Database.Exec("DELETE FROM items WHERE id = ?", id)
	if err != nil {
		return err
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return errors.New("item not found")
	}
	return nil
}
