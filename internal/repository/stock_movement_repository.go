package repository

import (
	"context"
	"errors"

	"github.com/rashik-mahmud/argho/internal/domain"
	"gorm.io/gorm"
)

// StockMovementRepository implements domain.StockMovementRepository using GORM
type StockMovementRepository struct {
	db *gorm.DB
}

// NewStockMovementRepository creates a new stock movement repository
func NewStockMovementRepository(db *gorm.DB) *StockMovementRepository {
	return &StockMovementRepository{db: db}
}

// Create creates a new stock movement
func (r *StockMovementRepository) Create(ctx context.Context, movement *domain.StockMovement) error {
	return r.db.WithContext(ctx).Create(movement).Error
}

// GetByID retrieves a stock movement by ID
func (r *StockMovementRepository) GetByID(ctx context.Context, id string) (*domain.StockMovement, error) {
	var movement domain.StockMovement
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&movement).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &movement, nil
}

// GetByProductID retrieves stock movements by product ID with pagination
func (r *StockMovementRepository) GetByProductID(ctx context.Context, productID string, limit, offset int) ([]*domain.StockMovement, int64, error) {
	var movements []*domain.StockMovement
	var total int64

	// Get total count
	if err := r.db.WithContext(ctx).
		Model(&domain.StockMovement{}).
		Where("product_id = ?", productID).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	if err := r.db.WithContext(ctx).
		Where("product_id = ?", productID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&movements).Error; err != nil {
		return nil, 0, err
	}

	return movements, total, nil
}

// GetByWarehouseID retrieves stock movements by warehouse ID with pagination
func (r *StockMovementRepository) GetByWarehouseID(ctx context.Context, warehouseID string, limit, offset int) ([]*domain.StockMovement, int64, error) {
	var movements []*domain.StockMovement
	var total int64

	// Get total count
	if err := r.db.WithContext(ctx).
		Model(&domain.StockMovement{}).
		Where("warehouse_id = ?", warehouseID).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	if err := r.db.WithContext(ctx).
		Where("warehouse_id = ?", warehouseID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&movements).Error; err != nil {
		return nil, 0, err
	}

	return movements, total, nil
}

// GetAll retrieves all stock movements with pagination
func (r *StockMovementRepository) GetAll(ctx context.Context, limit, offset int) ([]*domain.StockMovement, int64, error) {
	var movements []*domain.StockMovement
	var total int64

	// Get total count
	if err := r.db.WithContext(ctx).Model(&domain.StockMovement{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	if err := r.db.WithContext(ctx).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&movements).Error; err != nil {
		return nil, 0, err
	}

	return movements, total, nil
}
