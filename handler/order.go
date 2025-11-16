package handler

import (
	"fmt"
	"net/http"
)

type Order struct {
}

func (*Order) Create(w http.ResponseWriter, r *http.Request) {
	fmt.Println("create an order")
}

func (*Order) List(w http.ResponseWriter, r *http.Request) {
	fmt.Println("list all orders")
}

func (*Order) GetByID(w http.ResponseWriter, r *http.Request) {
	fmt.Println("get an order by ID")
}

func (*Order) UpdateByID(w http.ResponseWriter, r *http.Request) {
	fmt.Println("update an order by ID")
}

func (*Order) DeleteByID(w http.ResponseWriter, r *http.Request) {
	fmt.Println("delete an order by ID")
}
