package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// ==========================================
// 1. KONSTANTA & STRUKTUR DATA
// ==========================================
const (
	MAX_PRODUCTS          = 100
	MAX_TRANSACTIONS      = 50
	MAX_TRANSACTION_ITEMS = 10
)

type Product struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Price    int    `json:"price"`
	Stock    int    `json:"stock"`
}

type TransactionItem struct {
	ProductID int `json:"product_id"`
	Quantity  int `json:"quantity"`
	Subtotal  int `json:"subtotal"`
}

type Transaction struct {
	ID        int                                    `json:"id"`
	Date      string                                 `json:"date"`
	Items     [MAX_TRANSACTION_ITEMS]TransactionItem `json:"items"`
	ItemCount int                                    `json:"item_count"`
	Total     int                                    `json:"total"`
}

// ==========================================
// 2. GLOBAL VARIABLES / STATE
// ==========================================
var Products [MAX_PRODUCTS]Product
var ProductCount = 0

var Transactions [MAX_TRANSACTIONS]Transaction
var TransactionCount = 0

func init() {
	// Seed initial product database for demonstration
	Products[0] = Product{ID: 1, Name: "Indomie Goreng", Category: "Food", Price: 3500, Stock: 50}
	Products[1] = Product{ID: 2, Name: "Coca Cola 390ml", Category: "Beverage", Price: 6000, Stock: 30}
	Products[2] = Product{ID: 3, Name: "Pringles Sour Cream", Category: "Food", Price: 22000, Stock: 15}
	Products[3] = Product{ID: 4, Name: "AQUA Mineral 600ml", Category: "Beverage", Price: 4000, Stock: 100}
	Products[4] = Product{ID: 5, Name: "Lifebuoy Body Wash", Category: "Personal Care", Price: 18500, Stock: 25}
	ProductCount = 5
}

// ==========================================
// 3. FUNGSI SEARCHING & SORTING
// ==========================================

// Binary Search wajib dilakukan saat array Products terurut berdasarkan ID
func BinarySearchByID(targetID int) int {
	low := 0
	high := ProductCount - 1
	for low <= high {
		mid := low + (high-low)/2
		if Products[mid].ID == targetID {
			return mid
		} else if Products[mid].ID < targetID {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return -1
}

// Sequential Search mencocokkan nama secara case-insensitive / parsial
func SequentialSearchByName(targetName string) int {
	for i := 0; i < ProductCount; i++ {
		if strings.ToLower(Products[i].Name) == strings.ToLower(targetName) {
			return i
		}
	}
	return -1
}

// Sort bawaan untuk memastikan kestabilan data internal berdasarkan ID
func SortProductsByID() {
	for i := 1; i < ProductCount; i++ {
		key := Products[i]
		j := i - 1
		for j >= 0 && Products[j].ID > key.ID {
			Products[j+1] = Products[j]
			j--
		}
		Products[j+1] = key
	}
}

// Mengembalikan duplikasi array terurut tanpa merusak data utama global
func SelectionSortByPrice(asc bool) [MAX_PRODUCTS]Product {
	var sorted = Products
	for i := 0; i < ProductCount-1; i++ {
		idx := i
		for j := i + 1; j < ProductCount; j++ {
			if asc {
				if sorted[j].Price < sorted[idx].Price {
					idx = j
				}
			} else {
				if sorted[j].Price > sorted[idx].Price {
					idx = j
				}
			}
		}
		sorted[i], sorted[idx] = sorted[idx], sorted[i]
	}
	return sorted
}

// Mengembalikan duplikasi array terurut berdasarkan Stock
func InsertionSortByStock(asc bool) [MAX_PRODUCTS]Product {
	var sorted = Products
	for i := 1; i < ProductCount; i++ {
		key := sorted[i]
		j := i - 1
		if asc {
			for j >= 0 && sorted[j].Stock > key.Stock {
				sorted[j+1] = sorted[j]
				j--
			}
		} else {
			for j >= 0 && sorted[j].Stock < key.Stock {
				sorted[j+1] = sorted[j]
				j--
			}
		}
		sorted[j+1] = key
	}
	return sorted
}

// Mengembalikan duplikasi transaksi terurut berdasarkan Total
func SelectionSortTransactionsByTotal(asc bool) [MAX_TRANSACTIONS]Transaction {
	var sorted = Transactions
	for i := 0; i < TransactionCount-1; i++ {
		idx := i
		for j := i + 1; j < TransactionCount; j++ {
			if asc {
				if sorted[j].Total < sorted[idx].Total {
					idx = j
				}
			} else {
				if sorted[j].Total > sorted[idx].Total {
					idx = j
				}
			}
		}
		sorted[i], sorted[idx] = sorted[idx], sorted[i]
	}
	return sorted
}

// ==========================================
// 4. FUNGSI CRUD MANAGEMENT
// ==========================================

func UpdateProductByID(id int, name, category string, price, stock int) bool {
	for i := 0; i < ProductCount; i++ {
		if Products[i].ID == id {
			Products[i].Name = name
			Products[i].Category = category
			Products[i].Price = price
			Products[i].Stock = stock
			return true
		}
	}
	return false
}

func DeleteProductByID(id int) bool {
	idx := -1

	for i := 0; i < ProductCount && idx == -1; i++ {
		if Products[i].ID == id {
			idx = i
		}
	}

	if idx != -1 {
		for i := idx; i < ProductCount-1; i++ {
			Products[i] = Products[i+1]
		}
		ProductCount--
		return true
	}

	return false
}

// ==========================================
// 5. SERIALIZATION FUNCTIONS
// ==========================================

func serializeProducts(arr [MAX_PRODUCTS]Product, count int) string {
	var jsonStr = "["
	var i = 0
	for i < count {
		p := arr[i]
		jsonStr += fmt.Sprintf(`{"id":%d,"name":%q,"category":%q,"price":%d,"stock":%d}`, p.ID, p.Name, p.Category, p.Price, p.Stock)
		if i < count-1 {
			jsonStr += ","
		}
		i++
	}
	jsonStr += "]"
	return jsonStr
}

func serializeTransactions(arr [MAX_TRANSACTIONS]Transaction, count int) string {
	var jsonStr = "["
	var i = 0
	for i < count {
		t := arr[i]
		var itemsJson = "["
		var j = 0
		for j < t.ItemCount {
			item := t.Items[j]
			pIdx := BinarySearchByID(item.ProductID)
			pName := "Unknown Product"
			if pIdx != -1 {
				pName = Products[pIdx].Name
			}
			itemsJson += fmt.Sprintf(`{"product_id":%d,"product_name":%q,"quantity":%d,"subtotal":%d}`, item.ProductID, pName, item.Quantity, item.Subtotal)
			if j < t.ItemCount-1 {
				itemsJson += "," // Baris jsonStr += "," di sini sudah dihapus
			}
			j++
		}
		itemsJson += "]"

		jsonStr += fmt.Sprintf(`{"id":%d,"date":%q,"items":%s,"total":%d}`, t.ID, t.Date, itemsJson, t.Total)
		if i < count-1 {
			jsonStr += ","
		}
		i++
	}
	jsonStr += "]"
	return jsonStr
}

func GetTodayRevenue() int {
	total := 0
	today := time.Now().Format("2006-01-02")

	for i := 0; i < TransactionCount; i++ {
		if strings.HasPrefix(Transactions[i].Date, today) {
			total += Transactions[i].Total
		}
	}

	return total
}

// ==========================================
// 6. HTTP HANDLERS & MAIN
// ==========================================

func handleProducts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method == "GET" {
		query := r.URL.Query()
		sortBy := query.Get("sort_by")
		order := query.Get("order")
		searchName := query.Get("search_name")
		searchIDStr := query.Get("search_id")

		if searchIDStr != "" {
			searchID, err := strconv.Atoi(searchIDStr)
			if err == nil {
				SortProductsByID() // Binary search butuh data terurut ID
				idx := BinarySearchByID(searchID)
				if idx != -1 {
					var singleProductArr [MAX_PRODUCTS]Product
					singleProductArr[0] = Products[idx]
					w.Write([]byte(serializeProducts(singleProductArr, 1)))
				} else {
					w.Write([]byte("[]"))
				}
				return
			}
		}

		if searchName != "" {
			idx := SequentialSearchByName(searchName)
			if idx != -1 {
				var singleProductArr [MAX_PRODUCTS]Product
				singleProductArr[0] = Products[idx]
				w.Write([]byte(serializeProducts(singleProductArr, 1)))
			} else {
				w.Write([]byte("[]"))
			}
			return
		}

		isAscending := order != "desc"
		if sortBy == "price" {
			sortedProducts := SelectionSortByPrice(isAscending)
			w.Write([]byte(serializeProducts(sortedProducts, ProductCount)))
		} else if sortBy == "stock" {
			sortedProducts := InsertionSortByStock(isAscending)
			w.Write([]byte(serializeProducts(sortedProducts, ProductCount)))
		} else {
			SortProductsByID()
			w.Write([]byte(serializeProducts(Products, ProductCount)))
		}
		return
	}

	if r.Method == "POST" {
		var input struct {
			Name     string `json:"name"`
			Category string `json:"category"`
			Price    int    `json:"price"`
			Stock    int    `json:"stock"`
		}
		err := json.NewDecoder(r.Body).Decode(&input)
		if err != nil || input.Name == "" || input.Price <= 0 || input.Stock < 0 {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"Invalid product input"}`))
			return
		}

		if ProductCount >= MAX_PRODUCTS {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"Product catalog is full"}`))
			return
		}

		maxID := 0
		i := 0
		for i < ProductCount {
			if Products[i].ID > maxID {
				maxID = Products[i].ID
			}
			i++
		}
		newID := maxID + 1

		Products[ProductCount] = Product{
			ID:       newID,
			Name:     input.Name,
			Category: input.Category,
			Price:    input.Price,
			Stock:    input.Stock,
		}
		ProductCount++

		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(fmt.Sprintf(`{"id":%d,"message":"Product created successfully"}`, newID)))
		return
	}

	if r.Method == "PUT" {
		var input struct {
			ID       int    `json:"id"`
			Name     string `json:"name"`
			Category string `json:"category"`
			Price    int    `json:"price"`
			Stock    int    `json:"stock"`
		}
		err := json.NewDecoder(r.Body).Decode(&input)
		if err != nil || input.ID <= 0 || input.Name == "" || input.Price <= 0 || input.Stock < 0 {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"Invalid product update input"}`))
			return
		}

		succeeded := UpdateProductByID(input.ID, input.Name, input.Category, input.Price, input.Stock)
		if succeeded {
			w.Write([]byte(`{"message":"Product updated successfully"}`))
		} else {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error":"Product not found"}`))
		}
		return
	}

	if r.Method == "DELETE" {
		idStr := r.URL.Query().Get("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"Invalid product ID"}`))
			return
		}

		succeeded := DeleteProductByID(id)
		if succeeded {
			w.Write([]byte(`{"message":"Product deleted successfully"}`))
		} else {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error":"Product not found"}`))
		}
		return
	}

	w.WriteHeader(http.StatusMethodNotAllowed)
}

func handleTransactions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method == "GET" {
		query := r.URL.Query()
		sortBy := query.Get("sort_by")
		order := query.Get("order")

		isAscending := order != "desc"

		if sortBy == "total" {
			sortedTx := SelectionSortTransactionsByTotal(isAscending)
			w.Write([]byte(serializeTransactions(sortedTx, TransactionCount)))
		} else {
			w.Write([]byte(serializeTransactions(Transactions, TransactionCount)))
		}
		return
	}

	if r.Method == "POST" {
		var input struct {
			Items [MAX_TRANSACTION_ITEMS]struct {
				ProductID int `json:"product_id"`
				Quantity  int `json:"quantity"`
			} `json:"items"`
		}

		err := json.NewDecoder(r.Body).Decode(&input)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"Invalid checkout payload"}`))
			return
		}

		if TransactionCount >= MAX_TRANSACTIONS {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"Transaction registry is full"}`))
			return
		}

		activeCount := 0
		index := 0
		stopSearch := false
		for index < MAX_TRANSACTION_ITEMS && !stopSearch {
			if input.Items[index].ProductID != 0 && input.Items[index].Quantity > 0 {
				activeCount++
				index++
			} else {
				stopSearch = true
			}
		}

		if activeCount == 0 {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error":"No valid items in purchase"}`))
			return
		}

		var tempItems [MAX_TRANSACTION_ITEMS]TransactionItem
		totalAmount := 0
		valid := true
		validationError := ""

		i := 0
		stopValidation := false

		// Pastikan data terurut ID sebelum dipakai oleh Binary Search transaksi
		SortProductsByID()

		for i < activeCount && !stopValidation {
			item := input.Items[i]
			pIdx := BinarySearchByID(item.ProductID)
			if pIdx == -1 {
				valid = false
				validationError = fmt.Sprintf("Product ID %d not found", item.ProductID)
				stopValidation = true
			} else if Products[pIdx].Stock < item.Quantity {
				valid = false
				validationError = fmt.Sprintf("Insufficient stock for product %s (available: %d)", Products[pIdx].Name, Products[pIdx].Stock)
				stopValidation = true
			} else {
				subtotal := Products[pIdx].Price * item.Quantity
				tempItems[i] = TransactionItem{
					ProductID: item.ProductID,
					Quantity:  item.Quantity,
					Subtotal:  subtotal,
				}
				totalAmount += subtotal
				i++
			}
		}

		if !valid {
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(fmt.Sprintf(`{"error":%q}`, validationError)))
			return
		}

		j := 0
		for j < activeCount {
			item := tempItems[j]
			pIdx := BinarySearchByID(item.ProductID)
			Products[pIdx].Stock -= item.Quantity
			j++
		}

		newTxID := TransactionCount + 1
		currentTime := time.Now().Format("2006-01-02 15:04:05")

		Transactions[TransactionCount] = Transaction{
			ID:        newTxID,
			Date:      currentTime,
			Items:     tempItems,
			ItemCount: activeCount,
			Total:     totalAmount,
		}
		TransactionCount++

		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(fmt.Sprintf(`{"id":%d,"total":%d,"message":"Transaction successful"}`, newTxID, totalAmount)))
		return
	}

	w.WriteHeader(http.StatusMethodNotAllowed)
}

func handleRevenue(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    revenue := GetTodayRevenue()

    w.Write([]byte(
        fmt.Sprintf(
            `{"date":"%s","revenue":%d}`,
            time.Now().Format("2006-01-02"),
            revenue,
        ),
    ))
}

func main() {
	http.Handle("/", http.FileServer(http.Dir("./frontend")))

	http.HandleFunc("/api/products", handleProducts)
	http.HandleFunc("/api/transactions", handleTransactions)
	http.HandleFunc("/api/revenue", handleRevenue)

	fmt.Println("Server running on http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Printf("Server failed to start: %v\n", err)
	}
}
