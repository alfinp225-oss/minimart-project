package main

import (
	"testing"
)

func resetState() {
	// Clear the global state
	Products = [MAX_PRODUCTS]Product{}
	ProductCount = 0

	Transactions = [MAX_TRANSACTIONS]Transaction{}
	TransactionCount = 0

	// Seed some initial products for testing
	Products[0] = Product{ID: 3, Name: "Indomie", Category: "Food", Price: 3500, Stock: 50}
	Products[1] = Product{ID: 1, Name: "AQUA 600ml", Category: "Beverage", Price: 4000, Stock: 100}
	Products[2] = Product{ID: 5, Name: "Lifebuoy", Category: "Personal Care", Price: 18500, Stock: 25}
	Products[3] = Product{ID: 2, Name: "Coca Cola", Category: "Beverage", Price: 6000, Stock: 30}
	Products[4] = Product{ID: 4, Name: "Pringles", Category: "Food", Price: 22000, Stock: 15}
	ProductCount = 5
}

func TestSequentialSearchByName(t *testing.T) {
	resetState()

	// Find existing product (case-insensitive)
	idx := SequentialSearchByName("coca cola")
	if idx == -1 {
		t.Errorf("Expected to find Coca Cola, got -1")
	} else if Products[idx].ID != 2 {
		t.Errorf("Expected ID 2 for Coca Cola, got ID %d", Products[idx].ID)
	}

	// Find non-existing product
	idx = SequentialSearchByName("Golda Coffee")
	if idx != -1 {
		t.Errorf("Expected not to find Golda Coffee, got index %d", idx)
	}
}

func TestBinarySearchByID(t *testing.T) {
	resetState()

	// Binary search should sort the array by ID first
	idx := BinarySearchByID(5)
	if idx == -1 {
		t.Errorf("Expected to find ID 5, got -1")
	} else if Products[idx].Name != "Lifebuoy" {
		t.Errorf("Expected name 'Lifebuoy' for ID 5, got '%s'", Products[idx].Name)
	}

	// Non-existing ID
	idx = BinarySearchByID(99)
	if idx != -1 {
		t.Errorf("Expected not to find ID 99, got index %d", idx)
	}
}

func TestSelectionSortByPrice(t *testing.T) {
	resetState()

	// Selection sort by Price ascending
	sortedAsc := SelectionSortByPrice(true)
	if sortedAsc[0].Price != 3500 || sortedAsc[4].Price != 22000 {
		t.Errorf("Ascending price sort failed. Min price: %d, Max price: %d", sortedAsc[0].Price, sortedAsc[4].Price)
	}

	// Selection sort by Price descending
	sortedDesc := SelectionSortByPrice(false)
	if sortedDesc[0].Price != 22000 || sortedDesc[4].Price != 3500 {
		t.Errorf("Descending price sort failed. Max price: %d, Min price: %d", sortedDesc[0].Price, sortedDesc[4].Price)
	}
}

func TestInsertionSortByStock(t *testing.T) {
	resetState()

	// Insertion sort by Stock ascending
	sortedAsc := InsertionSortByStock(true)
	if sortedAsc[0].Stock != 15 || sortedAsc[4].Stock != 100 {
		t.Errorf("Ascending stock sort failed. Min stock: %d, Max stock: %d", sortedAsc[0].Stock, sortedAsc[4].Stock)
	}

	// Insertion sort by Stock descending
	sortedDesc := InsertionSortByStock(false)
	if sortedDesc[0].Stock != 100 || sortedDesc[4].Stock != 15 {
		t.Errorf("Descending stock sort failed. Max stock: %d, Min stock: %d", sortedDesc[0].Stock, sortedDesc[4].Stock)
	}
}

func TestDeleteProductByID(t *testing.T) {
	resetState()

	// Delete product ID 3 (Indomie)
	succeeded := DeleteProductByID(3)
	if !succeeded {
		t.Fatalf("Expected deletion of ID 3 to succeed")
	}
	if ProductCount != 4 {
		t.Errorf("Expected ProductCount to be 4, got %d", ProductCount)
	}

	// Confirm ID 3 is no longer there
	idx := BinarySearchByID(3)
	if idx != -1 {
		t.Errorf("Expected product ID 3 to be deleted, but found at index %d", idx)
	}
}

func TestUpdateProductByID(t *testing.T) {
	resetState()

	succeeded := UpdateProductByID(2, "Coca Cola Zero", "Beverage", 7500, 45)
	if !succeeded {
		t.Fatalf("Expected update of ID 2 to succeed")
	}

	idx := BinarySearchByID(2)
	if idx == -1 {
		t.Fatalf("Product ID 2 not found after update")
	}
	if Products[idx].Name != "Coca Cola Zero" || Products[idx].Price != 7500 || Products[idx].Stock != 45 {
		t.Errorf("Product ID 2 not updated correctly: %+v", Products[idx])
	}
}
