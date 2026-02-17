package repository

import (
	"context"
	"errors"

	"github.com/rashik-mahmud/argho/internal/domain"
	"gorm.io/gorm"
)

// WarehouseRepository implements domain.WarehouseRepository using GORM
type WarehouseRepository struct {
	db *gorm.DB
}

// NewWarehouseRepository creates a new warehouse repository
func NewWarehouseRepository(db *gorm.DB) *WarehouseRepository {
	return &WarehouseRepository{db: db}
}

// Create creates a new warehouse
func (r *WarehouseRepository) Create(ctx context.Context, warehouse *domain.Warehouse) error {
	return r.db.WithContext(ctx).Create(warehouse).Error
}

// GetByID retrieves a warehouse by ID
func (r *WarehouseRepository) GetByID(ctx context.Context, id string) (*domain.Warehouse, error) {
	var warehouse domain.Warehouse
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&warehouse).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &warehouse, nil
}

// GetAll retrieves all warehouses
func (r *WarehouseRepository) GetAll(ctx context.Context) ([]*domain.Warehouse, error) {
	var warehouses []*domain.Warehouse
	if err := r.db.WithContext(ctx).
		Where("is_active = ?", true).
		Find(&warehouses).Error; err != nil {
		return nil, err
	}
	return warehouses, nil
}

// Update updates a warehouse
func (r *WarehouseRepository) Update(ctx context.Context, warehouse *domain.Warehouse) error {
	return r.db.WithContext(ctx).Save(warehouse).Error
}

// Delete soft deletes a warehouse
func (r *WarehouseRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&domain.Warehouse{}, "id = ?", id).Error
}
