package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/gorilla/mux"
)

// Order model
type Order struct {
	ID     int    `json:"id"`
	Item   string `json:"item"`
	Amount int    `json:"amount"`
}

// In-memory storage
var orders = make(map[int]Order)
var idCounter = 1

// Create Order
func createOrder(w http.ResponseWriter, r *http.Request) {
	var order Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}
	order.ID = idCounter
	idCounter++
	orders[order.ID] = order

	// Include instance info in response
	resp := map[string]interface{}{
		"order":    order,
		"instance": port,
	}

	fmt.Printf("Serving order %+v on instance %s\n", order, port)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// Get Order by ID
func getOrder(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	order, exists := orders[id]
	if !exists {
		http.Error(w, "Order not found", http.StatusNotFound)
		return
	}
	// Include instance info in response
	resp := map[string]interface{}{
		"order":    order,
		"instance": port,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// Update Order
func updateOrder(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	_, exists := orders[id]
	if !exists {
		http.Error(w, "Order not found", http.StatusNotFound)
		return
	}

	var updated Order
	if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}
	updated.ID = id
	orders[id] = updated

	// Include instance info in response
	resp := map[string]interface{}{
		"order":    updated,
		"instance": port,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// Delete Order
func deleteOrder(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	_, exists := orders[id]
	if !exists {
		http.Error(w, "Order not found", http.StatusNotFound)
		return
	}

	delete(orders, id)
	w.WriteHeader(http.StatusNoContent)
}

// List all Orders
func listOrders(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	// Include instance info in response
	resp := map[string]interface{}{
		"order":    orders,
		"instance": port,
	}
	json.NewEncoder(w).Encode(resp)
}

var port string

// Setup Router
func main() {
	if len(os.Args) < 2 {
		log.Fatal("Please provide port number, e.g., go run main.go 8081")
	}
	port = os.Args[1]

	r := mux.NewRouter()

	r.HandleFunc("/order/create", createOrder).Methods("POST")
	r.HandleFunc("/order/{id}", getOrder).Methods("GET")
	r.HandleFunc("/order/{id}", updateOrder).Methods("PUT")
	r.HandleFunc("/order/{id}", deleteOrder).Methods("DELETE")
	r.HandleFunc("/order/list", listOrders).Methods("GET")

	fmt.Printf("Order Service running on port %s 🚀", port)
	http.ListenAndServe(":"+port, r)
}
