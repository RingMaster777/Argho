package domain

import (
	"time"

	"github.com/google/uuid"
)

// Product represents a product in the inventory system
type Product struct {
	ID          string    `gorm:"primaryKey"`
	SKU         string    `gorm:"uniqueIndex"`
	Name        string    `gorm:"index"`
	Description string
	Category    string    `gorm:"index"`
	Price       float64
	CostPrice   float64
	Quantity    int32
	MinQuantity int32
	MaxQuantity int32
	WarehouseID string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time `gorm:"index"`
}

// CreateProductRequest represents the request to create a product
type CreateProductRequest struct {
	SKU         string  `json:"sku" validate:"required,min=3,max=50"`
	Name        string  `json:"name" validate:"required,min=2,max=255"`
	Description string  `json:"description" validate:"max=500"`
	Category    string  `json:"category" validate:"required"`
	Price       float64 `json:"price" validate:"required,gt=0"`
	CostPrice   float64 `json:"cost_price" validate:"required,gt=0"`
	MinQuantity int32   `json:"min_quantity" validate:"min=0"`
	MaxQuantity int32   `json:"max_quantity" validate:"gt=0"`
	WarehouseID string  `json:"warehouse_id" validate:"required,uuid"`
}

// UpdateProductRequest represents the request to update a product
type UpdateProductRequest struct {
	Name        *string  `json:"name" validate:"omitempty,min=2,max=255"`
	Description *string  `json:"description" validate:"omitempty,max=500"`
	Category    *string  `json:"category"`
	Price       *float64 `json:"price" validate:"omitempty,gt=0"`
	CostPrice   *float64 `json:"cost_price" validate:"omitempty,gt=0"`
	MinQuantity *int32   `json:"min_quantity" validate:"omitempty,min=0"`
	MaxQuantity *int32   `json:"max_quantity" validate:"omitempty,gt=0"`
	IsActive    *bool    `json:"is_active"`
}

// ProductResponse represents the response for product data
type ProductResponse struct {
	ID          string    `json:"id"`
	SKU         string    `json:"sku"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Category    string    `json:"category"`
	Price       float64   `json:"price"`
	CostPrice   float64   `json:"cost_price"`
	Quantity    int32     `json:"quantity"`
	MinQuantity int32     `json:"min_quantity"`
	MaxQuantity int32     `json:"max_quantity"`
	WarehouseID string    `json:"warehouse_id"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// NewProduct creates a new product with UUID
func NewProduct(req CreateProductRequest) *Product {
	return &Product{
		ID:          uuid.New().String(),
		SKU:         req.SKU,
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
		Price:       req.Price,
		CostPrice:   req.CostPrice,
		MinQuantity: req.MinQuantity,
		MaxQuantity: req.MaxQuantity,
		WarehouseID: req.WarehouseID,
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}

// ToResponse converts Product to ProductResponse
func (p *Product) ToResponse() *ProductResponse {
	return &ProductResponse{
		ID:          p.ID,
		SKU:         p.SKU,
		Name:        p.Name,
		Description: p.Description,
		Category:    p.Category,
		Price:       p.Price,
		CostPrice:   p.CostPrice,
		Quantity:    p.Quantity,
		MinQuantity: p.MinQuantity,
		MaxQuantity: p.MaxQuantity,
		WarehouseID: p.WarehouseID,
		IsActive:    p.IsActive,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}
