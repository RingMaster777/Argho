package repository

import (
	"context"
	"errors"

	"github.com/rashik-mahmud/argho/internal/domain"
	"gorm.io/gorm"
)

// ProductRepository implements domain.ProductRepository using GORM
type ProductRepository struct {
	db *gorm.DB
}

// NewProductRepository creates a new product repository
func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

// Create creates a new product
func (r *ProductRepository) Create(ctx context.Context, product *domain.Product) error {
	return r.db.WithContext(ctx).Create(product).Error
}

// GetByID retrieves a product by ID
func (r *ProductRepository) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	var product domain.Product
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&product).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &product, nil
}

// GetBySKU retrieves a product by SKU
func (r *ProductRepository) GetBySKU(ctx context.Context, sku string) (*domain.Product, error) {
	var product domain.Product
	if err := r.db.WithContext(ctx).Where("sku = ?", sku).First(&product).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &product, nil
}

// GetAll retrieves all products with pagination
func (r *ProductRepository) GetAll(ctx context.Context, limit, offset int) ([]*domain.Product, int64, error) {
	var products []*domain.Product
	var total int64

	// Get total count
	if err := r.db.WithContext(ctx).Model(&domain.Product{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	if err := r.db.WithContext(ctx).
		Limit(limit).
		Offset(offset).
		Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// GetByWarehouse retrieves products by warehouse with pagination
func (r *ProductRepository) GetByWarehouse(ctx context.Context, warehouseID string, limit, offset int) ([]*domain.Product, int64, error) {
	var products []*domain.Product
	var total int64

	// Get total count
	if err := r.db.WithContext(ctx).
		Model(&domain.Product{}).
		Where("warehouse_id = ?", warehouseID).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	if err := r.db.WithContext(ctx).
		Where("warehouse_id = ?", warehouseID).
		Limit(limit).
		Offset(offset).
		Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// Update updates a product
func (r *ProductRepository) Update(ctx context.Context, product *domain.Product) error {
	return r.db.WithContext(ctx).Save(product).Error
}

// Delete soft deletes a product
func (r *ProductRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&domain.Product{}, "id = ?", id).Error
}

// UpdateQuantity updates the quantity of a product
func (r *ProductRepository) UpdateQuantity(ctx context.Context, productID string, quantity int32) error {
	return r.db.WithContext(ctx).
		Model(&domain.Product{}).
		Where("id = ?", productID).
		Update("quantity", quantity).Error
}
