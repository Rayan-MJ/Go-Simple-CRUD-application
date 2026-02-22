package main

import (
	"crudappgo/api/sample"
	"crudappgo/api/sample/repository"
	"crudappgo/db"
	"log"
	"net/http"
)

func main() {
	
	conn, err := db.InitDB()
	if err != nil {
		log.Fatal("Could not connect to DB: ", err)
	}
	defer conn.Close() 

	itemRepo := &repository.SQLItemRepository{Database: conn}
	itemService := &sample.ItemService{Repo: itemRepo}
	itemController := &sample.ItemController{Service: itemService}

	mux := http.NewServeMux()
	mux.HandleFunc(sample.RouteRoot, sample.HandleRoot)
	mux.HandleFunc(sample.RouteItems, itemController.HandleGetAllItems)
	mux.HandleFunc(sample.RouteItemByID, itemController.HandleGetItemByID)
	mux.HandleFunc(sample.RouteItemCreate, itemController.HandleCreateItem)
	mux.HandleFunc(sample.RouteItemUpdate, itemController.HandleUpdateItem)
	mux.HandleFunc(sample.RouteItemDelete, itemController.HandleDeleteItem)

	log.Fatal(http.ListenAndServe(":5011", mux))
}
