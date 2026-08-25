package main

import (
	"testing"

	"github.com/rashik-mahmud/argho/internal/domain"
)

func TestUserNewUser(t *testing.T) {
	req := domain.RegisterRequest{
		Email:     "test@example.com",
		Password:  "password123",
		FirstName: "John",
		LastName:  "Doe",
	}

	user := domain.NewUser(req, "hashed_password")

	if user.Email != req.Email {
		t.Errorf("Expected email %s, got %s", req.Email, user.Email)
	}
	if !user.IsActive {
		t.Errorf("Expected user to be active")
	}
	if user.Role != "STAFF" {
		t.Errorf("Expected role STAFF, got %s", user.Role)
	}
}

func TestProductNewProduct(t *testing.T) {
	req := domain.CreateProductRequest{
		SKU:         "PROD001",
		Name:        "Test Product",
		Description: "Test",
		Category:    "Electronics",
		Price:       99.99,
		CostPrice:   49.99,
		MinQuantity: 10,
		MaxQuantity: 1000,
		WarehouseID: "warehouse-id",
	}

	product := domain.NewProduct(req)

	if product.SKU != req.SKU {
		t.Errorf("Expected SKU %s, got %s", req.SKU, product.SKU)
	}
	if !product.IsActive {
		t.Errorf("Expected product to be active")
	}
	if product.Quantity != 0 {
		t.Errorf("Expected quantity 0, got %d", product.Quantity)
	}
}
