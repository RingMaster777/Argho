package usecase

import (
	"context"

	"github.com/rashik-mahmud/argho/internal/domain"
	apperrors "github.com/rashik-mahmud/argho/pkg/errors"
)

// ProductUsecase handles product-related business logic
type ProductUsecase struct {
	productRepo   domain.ProductRepository
	warehouseRepo domain.WarehouseRepository
}

// NewProductUsecase creates a new product usecase
func NewProductUsecase(productRepo domain.ProductRepository, warehouseRepo domain.WarehouseRepository) *ProductUsecase {
	return &ProductUsecase{
		productRepo:   productRepo,
		warehouseRepo: warehouseRepo,
	}
}

// CreateProduct creates a new product
func (uc *ProductUsecase) CreateProduct(ctx context.Context, req domain.CreateProductRequest) (*domain.ProductResponse, error) {
	// Verify warehouse exists
	warehouse, err := uc.warehouseRepo.GetByID(ctx, req.WarehouseID)
	if err != nil {
		return nil, apperrors.NewInternalError("Failed to verify warehouse", err)
	}
	if warehouse == nil {
		return nil, apperrors.NewNotFoundError("Warehouse not found")
	}

	// Check if SKU already exists
	existingProduct, err := uc.productRepo.GetBySKU(ctx, req.SKU)
	if err != nil {
		return nil, apperrors.NewInternalError("Failed to check SKU", err)
	}
	if existingProduct != nil {
		return nil, apperrors.NewDuplicateError("Product with this SKU already exists")
	}

	// Create product
	product := domain.NewProduct(req)
	if err := uc.productRepo.Create(ctx, product); err != nil {
		return nil, apperrors.NewInternalError("Failed to create product", err)
	}

	return product.ToResponse(), nil
}

// GetProduct retrieves a product by ID
func (uc *ProductUsecase) GetProduct(ctx context.Context, productID string) (*domain.ProductResponse, error) {
	product, err := uc.productRepo.GetByID(ctx, productID)
	if err != nil {
		return nil, apperrors.NewInternalError("Failed to get product", err)
	}
	if product == nil {
		return nil, apperrors.NewNotFoundError("Product not found")
	}

	return product.ToResponse(), nil
}

// GetAllProducts retrieves all products with pagination
func (uc *ProductUsecase) GetAllProducts(ctx context.Context, limit, offset int) ([]*domain.ProductResponse, int64, error) {
	products, total, err := uc.productRepo.GetAll(ctx, limit, offset)
	if err != nil {
		return nil, 0, apperrors.NewInternalError("Failed to get products", err)
	}

	responses := make([]*domain.ProductResponse, len(products))
	for i, product := range products {
		responses[i] = product.ToResponse()
	}

	return responses, total, nil
}

// GetProductsByWarehouse retrieves products by warehouse with pagination
func (uc *ProductUsecase) GetProductsByWarehouse(ctx context.Context, warehouseID string, limit, offset int) ([]*domain.ProductResponse, int64, error) {
	// Verify warehouse exists
	warehouse, err := uc.warehouseRepo.GetByID(ctx, warehouseID)
	if err != nil {
		return nil, 0, apperrors.NewInternalError("Failed to verify warehouse", err)
	}
	if warehouse == nil {
		return nil, 0, apperrors.NewNotFoundError("Warehouse not found")
	}

	products, total, err := uc.productRepo.GetByWarehouse(ctx, warehouseID, limit, offset)
	if err != nil {
		return nil, 0, apperrors.NewInternalError("Failed to get products", err)
	}

	responses := make([]*domain.ProductResponse, len(products))
	for i, product := range products {
		responses[i] = product.ToResponse()
	}

	return responses, total, nil
}

// UpdateProduct updates a product
func (uc *ProductUsecase) UpdateProduct(ctx context.Context, productID string, req domain.UpdateProductRequest) (*domain.ProductResponse, error) {
	product, err := uc.productRepo.GetByID(ctx, productID)
	if err != nil {
		return nil, apperrors.NewInternalError("Failed to get product", err)
	}
	if product == nil {
		return nil, apperrors.NewNotFoundError("Product not found")
	}

	// Update fields if provided
	if req.Name != nil {
		product.Name = *req.Name
	}
	if req.Description != nil {
		product.Description = *req.Description
	}
	if req.Category != nil {
		product.Category = *req.Category
	}
	if req.Price != nil {
		product.Price = *req.Price
	}
	if req.CostPrice != nil {
		product.CostPrice = *req.CostPrice
	}
	if req.MinQuantity != nil {
		product.MinQuantity = *req.MinQuantity
	}
	if req.MaxQuantity != nil {
		product.MaxQuantity = *req.MaxQuantity
	}
	if req.IsActive != nil {
		product.IsActive = *req.IsActive
	}

	if err := uc.productRepo.Update(ctx, product); err != nil {
		return nil, apperrors.NewInternalError("Failed to update product", err)
	}

	return product.ToResponse(), nil
}

// DeleteProduct deletes a product
func (uc *ProductUsecase) DeleteProduct(ctx context.Context, productID string) error {
	product, err := uc.productRepo.GetByID(ctx, productID)
	if err != nil {
		return apperrors.NewInternalError("Failed to get product", err)
	}
	if product == nil {
		return apperrors.NewNotFoundError("Product not found")
	}

	if err := uc.productRepo.Delete(ctx, productID); err != nil {
		return apperrors.NewInternalError("Failed to delete product", err)
	}

	return nil
}
