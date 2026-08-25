package usecase

import (
	"context"

	"github.com/rashik-mahmud/argho/internal/domain"
	apperrors "github.com/rashik-mahmud/argho/pkg/errors"
)

// StockMovementUsecase handles stock movement-related business logic
type StockMovementUsecase struct {
	movementRepo domain.StockMovementRepository
	productRepo  domain.ProductRepository
}

// NewStockMovementUsecase creates a new stock movement usecase
func NewStockMovementUsecase(
	movementRepo domain.StockMovementRepository,
	productRepo domain.ProductRepository,
) *StockMovementUsecase {
	return &StockMovementUsecase{
		movementRepo: movementRepo,
		productRepo:  productRepo,
	}
}

// CreateStockMovement creates a new stock movement and updates product quantity
func (uc *StockMovementUsecase) CreateStockMovement(ctx context.Context, req domain.CreateStockMovementRequest, userID string) (*domain.StockMovementResponse, error) {
	// Get product
	product, err := uc.productRepo.GetByID(ctx, req.ProductID)
	if err != nil {
		return nil, apperrors.NewInternalError("Failed to get product", err)
	}
	if product == nil {
		return nil, apperrors.NewNotFoundError("Product not found")
	}

	// Create stock movement
	movement := domain.NewStockMovement(req, userID)
	if err := uc.movementRepo.Create(ctx, movement); err != nil {
		return nil, apperrors.NewInternalError("Failed to create stock movement", err)
	}

	// Update product quantity based on movement type
	newQuantity := product.Quantity
	switch req.Type {
	case "IN":
		newQuantity += req.Quantity
	case "OUT":
		newQuantity -= req.Quantity
	case "ADJUST":
		newQuantity = req.Quantity
	case "RETURN":
		newQuantity += req.Quantity
	}

	// Validate quantity doesn't go below zero
	if newQuantity < 0 {
		return nil, apperrors.NewInvalidInputError("Insufficient stock", "Product quantity cannot be negative")
	}

	// Update product quantity
	if err := uc.productRepo.UpdateQuantity(ctx, req.ProductID, newQuantity); err != nil {
		return nil, apperrors.NewInternalError("Failed to update product quantity", err)
	}

	return movement.ToResponse(), nil
}

// GetStockMovement retrieves a stock movement by ID
func (uc *StockMovementUsecase) GetStockMovement(ctx context.Context, movementID string) (*domain.StockMovementResponse, error) {
	movement, err := uc.movementRepo.GetByID(ctx, movementID)
	if err != nil {
		return nil, apperrors.NewInternalError("Failed to get stock movement", err)
	}
	if movement == nil {
		return nil, apperrors.NewNotFoundError("Stock movement not found")
	}

	return movement.ToResponse(), nil
}

// GetStockMovementsByProduct retrieves stock movements for a product with pagination
func (uc *StockMovementUsecase) GetStockMovementsByProduct(ctx context.Context, productID string, limit, offset int) ([]*domain.StockMovementResponse, int64, error) {
	// Verify product exists
	product, err := uc.productRepo.GetByID(ctx, productID)
	if err != nil {
		return nil, 0, apperrors.NewInternalError("Failed to verify product", err)
	}
	if product == nil {
		return nil, 0, apperrors.NewNotFoundError("Product not found")
	}

	movements, total, err := uc.movementRepo.GetByProductID(ctx, productID, limit, offset)
	if err != nil {
		return nil, 0, apperrors.NewInternalError("Failed to get stock movements", err)
	}

	responses := make([]*domain.StockMovementResponse, len(movements))
	for i, movement := range movements {
		responses[i] = movement.ToResponse()
	}

	return responses, total, nil
}

// GetStockMovementsByWarehouse retrieves stock movements for a warehouse with pagination
func (uc *StockMovementUsecase) GetStockMovementsByWarehouse(ctx context.Context, warehouseID string, limit, offset int) ([]*domain.StockMovementResponse, int64, error) {
	movements, total, err := uc.movementRepo.GetByWarehouseID(ctx, warehouseID, limit, offset)
	if err != nil {
		return nil, 0, apperrors.NewInternalError("Failed to get stock movements", err)
	}

	responses := make([]*domain.StockMovementResponse, len(movements))
	for i, movement := range movements {
		responses[i] = movement.ToResponse()
	}

	return responses, total, nil
}

// GetAllStockMovements retrieves all stock movements with pagination
func (uc *StockMovementUsecase) GetAllStockMovements(ctx context.Context, limit, offset int) ([]*domain.StockMovementResponse, int64, error) {
	movements, total, err := uc.movementRepo.GetAll(ctx, limit, offset)
	if err != nil {
		return nil, 0, apperrors.NewInternalError("Failed to get stock movements", err)
	}

	responses := make([]*domain.StockMovementResponse, len(movements))
	for i, movement := range movements {
		responses[i] = movement.ToResponse()
	}

	return responses, total, nil
}
