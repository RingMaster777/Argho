package domain

import (
	"time"

	"github.com/google/uuid"
)

// Warehouse represents a warehouse in the system
type Warehouse struct {
	ID        string    `gorm:"primaryKey"`
	Name      string    `gorm:"index;uniqueIndex:warehouse_location"`
	Location  string    `gorm:"uniqueIndex:warehouse_location"`
	Address   string
	City      string
	Country   string
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time `gorm:"index"`
}

// CreateWarehouseRequest represents the request to create a warehouse
type CreateWarehouseRequest struct {
	Name    string `json:"name" validate:"required,min=2,max=100"`
	Location string `json:"location" validate:"required,min=2,max=100"`
	Address string `json:"address" validate:"required,min=5,max=250"`
	City    string `json:"city" validate:"required,min=2,max=100"`
	Country string `json:"country" validate:"required,min=2,max=100"`
}

// UpdateWarehouseRequest represents the request to update a warehouse
type UpdateWarehouseRequest struct {
	Name     *string `json:"name" validate:"omitempty,min=2,max=100"`
	Location *string `json:"location" validate:"omitempty,min=2,max=100"`
	Address  *string `json:"address" validate:"omitempty,min=5,max=250"`
	City     *string `json:"city" validate:"omitempty,min=2,max=100"`
	Country  *string `json:"country" validate:"omitempty,min=2,max=100"`
	IsActive *bool   `json:"is_active"`
}

// WarehouseResponse represents the response for warehouse data
type WarehouseResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Location  string    `json:"location"`
	Address   string    `json:"address"`
	City      string    `json:"city"`
	Country   string    `json:"country"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewWarehouse creates a new warehouse with UUID
func NewWarehouse(req CreateWarehouseRequest) *Warehouse {
	return &Warehouse{
		ID:        uuid.New().String(),
		Name:      req.Name,
		Location:  req.Location,
		Address:   req.Address,
		City:      req.City,
		Country:   req.Country,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// ToResponse converts Warehouse to WarehouseResponse
func (w *Warehouse) ToResponse() *WarehouseResponse {
	return &WarehouseResponse{
		ID:        w.ID,
		Name:      w.Name,
		Location:  w.Location,
		Address:   w.Address,
		City:      w.City,
		Country:   w.Country,
		IsActive:  w.IsActive,
		CreatedAt: w.CreatedAt,
		UpdatedAt: w.UpdatedAt,
	}
}
