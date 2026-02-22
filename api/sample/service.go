package sample

import (
	"crudappgo/api/sample/model"
	"crudappgo/api/sample/repository"
)

type ItemService struct {
	Repo repository.ItemRepository
}

func (s *ItemService) GetAllItems() ([]model.Item, error) {
	return s.Repo.GetAllItems()
}
func (s *ItemService) GetItemByID(id int) (model.Item, error) {
	return s.Repo.GetItemByID(id)
}
func (s *ItemService) CreateItem(name string, price float64) error {
	return s.Repo.CreateItem(name, price)
}
func (s *ItemService) UpdateItem(id int, name string, price float64) error {
	return s.Repo.UpdateItem(id, name, price)
}
func (s *ItemService) DeleteItem(id int) error {
	return s.Repo.DeleteItem(id)
}
