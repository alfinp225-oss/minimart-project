package main

import "strings"

// MAX_PRODUCTS defines the static limit of products that can be stored.
const MAX_PRODUCTS = 100

// MAX_TRANSACTIONS defines the static limit of transactions that can be stored.
const MAX_TRANSACTIONS = 100

// MAX_TRANSACTION_ITEMS defines the maximum items allowed in a single transaction.
const MAX_TRANSACTION_ITEMS = 10

// Product represents a minimart item with stock and price.
type Product struct {
	ID       int
	Name     string
	Category string
	Price    int
	Stock    int
}

// TransactionItem represents a single product purchased within a transaction.
type TransactionItem struct {
	ProductID int
	Quantity  int
	Subtotal  int
}

// Transaction represents a completed purchase of goods.
type Transaction struct {
	ID        int
	Date      string
	Items     [MAX_TRANSACTION_ITEMS]TransactionItem
	ItemCount int
	Total     int
}

// Global static arrays for main data processing
// Constraint Compliance: "The use of global variables is permitted only for the main arrays that will be processed."
var Products [MAX_PRODUCTS]Product
var ProductCount int

var Transactions [MAX_TRANSACTIONS]Transaction
var TransactionCount int

// ==========================================
// SEARCH ALGORITHMS
// ==========================================

// SortProductsByID sorts the global Products array by ID in ascending order.
// This is a prerequisite helper for Binary Search.
// Specifications:
// - Parameters: None (mutates global Products and ProductCount)
// - Constraints: No break or continue statements.
func SortProductsByID() {
	var i = 0
	for i < ProductCount-1 {
		var minIdx = i
		var j = i + 1
		for j < ProductCount {
			if Products[j].ID < Products[minIdx].ID {
				minIdx = j
			}
			j++
		}
		if minIdx != i {
			temp := Products[i]
			Products[i] = Products[minIdx]
			Products[minIdx] = temp
		}
		i++
	}
}

// SequentialSearchByName searches for a product by its name using a sequential scan.
// This search is case-insensitive.
// Specifications:
// - Parameters:
//   - name: string (the product name to search for)
// - Returns:
//   - int: index of the product if found, or -1 if not found.
// - Constraints: No break or continue statements.
func SequentialSearchByName(name string) int {
	var foundIdx = -1
	var i = 0
	var found = false
	var targetLower = strings.ToLower(name)

	for i < ProductCount && !found {
		if strings.ToLower(Products[i].Name) == targetLower {
			foundIdx = i
			found = true
		} else {
			i++
		}
	}
	return foundIdx
}

// BinarySearchByID searches for a product by its ID using binary search.
// The array is sorted by ID prior to searching to ensure the search condition is met.
// Specifications:
// - Parameters:
//   - id: int (the product ID to search for)
// - Returns:
//   - int: index of the product if found, or -1 if not found.
// - Constraints: No break or continue statements.
func BinarySearchByID(id int) int {
	SortProductsByID()

	var low = 0
	var high = ProductCount - 1
	var foundIdx = -1
	var found = false

	for low <= high && !found {
		mid := low + (high-low)/2
		if Products[mid].ID == id {
			foundIdx = mid
			found = true
		} else if Products[mid].ID < id {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	return foundIdx
}

// DeleteProductByID deletes a product with the matching ID.
// Uses BinarySearchByID to locate the element, then shifts remaining items.
// Specifications:
// - Parameters:
//   - id: int (the product ID to delete)
// - Returns:
//   - bool: true if deleted, false if the product is not found.
// - Constraints: No break or continue statements.
func DeleteProductByID(id int) bool {
	idx := BinarySearchByID(id)
	var succeeded = false

	if idx != -1 {
		var i = idx
		for i < ProductCount-1 {
			Products[i] = Products[i+1]
			i++
		}
		Products[ProductCount-1] = Product{}
		ProductCount--
		succeeded = true
	}

	return succeeded
}

// UpdateProductByID updates a product's details.
// Uses BinarySearchByID to locate the element.
// Specifications:
// - Parameters:
//   - id: int (product ID to find)
//   - name: string (new product name)
//   - category: string (new product category)
//   - price: int (new product price)
//   - stock: int (new product stock count)
// - Returns:
//   - bool: true if updated, false if not found.
// - Constraints: No break or continue statements.
func UpdateProductByID(id int, name string, category string, price int, stock int) bool {
	idx := BinarySearchByID(id)
	var succeeded = false

	if idx != -1 {
		Products[idx].Name = name
		Products[idx].Category = category
		Products[idx].Price = price
		Products[idx].Stock = stock
		succeeded = true
	}

	return succeeded
}

// ==========================================
// SORT ALGORITHMS
// ==========================================

// SelectionSortByPrice sorts a copy of the Products array by Price.
// Selection sort is used for Price.
// Specifications:
// - Parameters:
//   - ascending: bool (true for ascending, false for descending)
// - Returns:
//   - [MAX_PRODUCTS]Product: sorted copy of Products
// - Constraints: No break or continue statements.
func SelectionSortByPrice(ascending bool) [MAX_PRODUCTS]Product {
	var sorted = Products
	var i = 0
	for i < ProductCount-1 {
		var extremeIdx = i
		var j = i + 1
		for j < ProductCount {
			var compare = false
			if ascending {
				compare = sorted[j].Price < sorted[extremeIdx].Price
			} else {
				compare = sorted[j].Price > sorted[extremeIdx].Price
			}
			if compare {
				extremeIdx = j
			}
			j++
		}
		if extremeIdx != i {
			temp := sorted[i]
			sorted[i] = sorted[extremeIdx]
			sorted[extremeIdx] = temp
		}
		i++
	}
	return sorted
}

// InsertionSortByStock sorts a copy of the Products array by Stock.
// Insertion sort is used for Stock.
// Specifications:
// - Parameters:
//   - ascending: bool (true for ascending, false for descending)
// - Returns:
//   - [MAX_PRODUCTS]Product: sorted copy of Products
// - Constraints: No break or continue statements.
func InsertionSortByStock(ascending bool) [MAX_PRODUCTS]Product {
	var sorted = Products
	var i = 1
	for i < ProductCount {
		key := sorted[i]
		var j = i - 1
		var stop = false
		for j >= 0 && !stop {
			var compare = false
			if ascending {
				compare = sorted[j].Stock > key.Stock
			} else {
				compare = sorted[j].Stock < key.Stock
			}
			if compare {
				sorted[j+1] = sorted[j]
				j--
			} else {
				stop = true
			}
		}
		sorted[j+1] = key
		i++
	}
	return sorted
}

// SelectionSortTransactionsByTotal sorts a copy of the Transactions array by Total amount.
// Specifications:
// - Parameters:
//   - ascending: bool (true for ascending, false for descending)
// - Returns:
//   - [MAX_TRANSACTIONS]Transaction: sorted copy of Transactions
// - Constraints: No break or continue statements.
func SelectionSortTransactionsByTotal(ascending bool) [MAX_TRANSACTIONS]Transaction {
	var sorted = Transactions
	var i = 0
	for i < TransactionCount-1 {
		var extremeIdx = i
		var j = i + 1
		for j < TransactionCount {
			var compare = false
			if ascending {
				compare = sorted[j].Total < sorted[extremeIdx].Total
			} else {
				compare = sorted[j].Total > sorted[extremeIdx].Total
			}
			if compare {
				extremeIdx = j
			}
			j++
		}
		if extremeIdx != i {
			temp := sorted[i]
			sorted[i] = sorted[extremeIdx]
			sorted[extremeIdx] = temp
		}
		i++
	}
	return sorted
}
