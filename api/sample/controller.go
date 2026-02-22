package sample

import (
	"crudappgo/api/sample/model"
	"encoding/json"
	"net/http"
	"strconv"
)

type ItemController struct {
	Service *ItemService
}

func HandleRoot(w http.ResponseWriter, r *http.Request) {
	_, err := w.Write([]byte("Hello User"))
	if err != nil {
		http.Error(w, "could not write to response:"+err.Error(), http.StatusInternalServerError)
	}
}

func (c *ItemController) HandleGetAllItems(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		items, errDB := c.Service.GetAllItems()
		if errDB != nil {
			http.Error(w, "could not get items from database: "+errDB.Error(), http.StatusInternalServerError)
		}
		err := json.NewEncoder(w).Encode(items)
		if err != nil {
			http.Error(w, "could not encode items: "+err.Error(), http.StatusInternalServerError)
		}
	default:
		http.Error(w, "method not allowed"+RouteItems, http.StatusMethodNotAllowed)
	}
}

func (c *ItemController) HandleGetItemByID(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		id, errId := strconv.Atoi(r.PathValue("id"))
		if errId != nil {
			http.Error(w, "could not convert id to int", http.StatusBadRequest)
			return
		}
		item, errDB := c.Service.GetItemByID(id)
		if errDB != nil {
			http.Error(w, "could not get item from database: "+errDB.Error(), http.StatusInternalServerError)
			return
		}
		err := json.NewEncoder(w).Encode(item)
		if err != nil {
			http.Error(w, "could not encode item: "+err.Error(), http.StatusInternalServerError)
		}
	default:
		http.Error(w, "method not allowed"+RouteItemByID, http.StatusMethodNotAllowed)
	}
}

func (c *ItemController) HandleCreateItem(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		w.Header().Set("Content-Type", "application/json")
		var item model.Item
		err := json.NewDecoder(r.Body).Decode(&item)
		if err != nil {
			http.Error(w, "could not decode item: "+err.Error(), http.StatusBadRequest)
			return
		}
		errDB := c.Service.CreateItem(item.Name, item.Price)
		if errDB != nil {
			http.Error(w, "could not create item in database: "+errDB.Error(), http.StatusInternalServerError)
			return
		}
	default:
		http.Error(w, "method not allowed"+RouteItemCreate, http.StatusMethodNotAllowed)
	}
}

func (c *ItemController) HandleUpdateItem(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		w.Header().Set("Content-Type", "application/json")
		var item model.Item
		err := json.NewDecoder(r.Body).Decode(&item)
		if err != nil {
			http.Error(w, "could not decode item: "+err.Error(), http.StatusBadRequest)
			return
		}
		errDB := c.Service.UpdateItem(item.ID, item.Name, item.Price)
		if errDB != nil {
			http.Error(w, "could not update item in database: "+errDB.Error(), http.StatusInternalServerError)
			return
		}
	default:
		http.Error(w, "method not allowed"+RouteItemUpdate, http.StatusMethodNotAllowed)
	}
}
func (c *ItemController) HandleDeleteItem(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodDelete:
		w.Header().Set("Content-Type", "application/json")
		id, errId := strconv.Atoi(r.URL.Query().Get("id"))
		if errId != nil {
			http.Error(w, "could not convert id to int: "+errId.Error(), http.StatusBadRequest)
			return
		}
		errDB := c.Service.DeleteItem(id)
		if errDB != nil {
			http.Error(w, "could not delete item from database: "+errDB.Error(), http.StatusInternalServerError)
			return
		}
	default:
		http.Error(w, "method not allowed"+RouteItemDelete, http.StatusMethodNotAllowed)
	}
}
