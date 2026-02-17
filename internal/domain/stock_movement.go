package domain

import (
	"time"

	"github.com/google/uuid"
)

// StockMovementType represents the type of stock movement
type StockMovementType string

const (
	StockIn  StockMovementType = "IN"
	StockOut StockMovementType = "OUT"
	Adjust   StockMovementType = "ADJUST"
	Return   StockMovementType = "RETURN"
)

// StockMovement represents a stock movement transaction
type StockMovement struct {
	ID              string    `gorm:"primaryKey"`
	ProductID       string    `gorm:"index"`
	WarehouseID     string    `gorm:"index"`
	Type            string    `gorm:"index"`
	Quantity        int32
	Reference       string // Order ID, PO ID, etc.
	Notes           string
	CreatedBy       string
	CreatedAt       time.Time
}

// CreateStockMovementRequest represents the request to create a stock movement
type CreateStockMovementRequest struct {
	ProductID   string `json:"product_id" validate:"required,uuid"`
	WarehouseID string `json:"warehouse_id" validate:"required,uuid"`
	Type        string `json:"type" validate:"required,oneof=IN OUT ADJUST RETURN"`
	Quantity    int32  `json:"quantity" validate:"required,gt=0"`
	Reference   string `json:"reference" validate:"max=100"`
	Notes       string `json:"notes" validate:"max=500"`
}

// StockMovementResponse represents the response for stock movement data
type StockMovementResponse struct {
	ID          string    `json:"id"`
	ProductID   string    `json:"product_id"`
	WarehouseID string    `json:"warehouse_id"`
	Type        string    `json:"type"`
	Quantity    int32     `json:"quantity"`
	Reference   string    `json:"reference"`
	Notes       string    `json:"notes"`
	CreatedBy   string    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
}

// NewStockMovement creates a new stock movement
func NewStockMovement(req CreateStockMovementRequest, userID string) *StockMovement {
	return &StockMovement{
		ID:          uuid.New().String(),
		ProductID:   req.ProductID,
		WarehouseID: req.WarehouseID,
		Type:        req.Type,
		Quantity:    req.Quantity,
		Reference:   req.Reference,
		Notes:       req.Notes,
		CreatedBy:   userID,
		CreatedAt:   time.Now(),
	}
}

// ToResponse converts StockMovement to StockMovementResponse
func (sm *StockMovement) ToResponse() *StockMovementResponse {
	return &StockMovementResponse{
		ID:          sm.ID,
		ProductID:   sm.ProductID,
		WarehouseID: sm.WarehouseID,
		Type:        sm.Type,
		Quantity:    sm.Quantity,
		Reference:   sm.Reference,
		Notes:       sm.Notes,
		CreatedBy:   sm.CreatedBy,
		CreatedAt:   sm.CreatedAt,
	}
}
