package usecase

import (
	"context"

	"github.com/rashik-mahmud/argho/internal/domain"
	apperrors "github.com/rashik-mahmud/argho/pkg/errors"
)

// WarehouseUsecase handles warehouse-related business logic
type WarehouseUsecase struct {
	warehouseRepo domain.WarehouseRepository
}

// NewWarehouseUsecase creates a new warehouse usecase
func NewWarehouseUsecase(warehouseRepo domain.WarehouseRepository) *WarehouseUsecase {
	return &WarehouseUsecase{
		warehouseRepo: warehouseRepo,
	}
}

// CreateWarehouse creates a new warehouse
func (uc *WarehouseUsecase) CreateWarehouse(ctx context.Context, req domain.CreateWarehouseRequest) (*domain.WarehouseResponse, error) {
	warehouse := domain.NewWarehouse(req)

	if err := uc.warehouseRepo.Create(ctx, warehouse); err != nil {
		return nil, apperrors.NewInternalError("Failed to create warehouse", err)
	}

	return warehouse.ToResponse(), nil
}

// GetWarehouse retrieves a warehouse by ID
func (uc *WarehouseUsecase) GetWarehouse(ctx context.Context, warehouseID string) (*domain.WarehouseResponse, error) {
	warehouse, err := uc.warehouseRepo.GetByID(ctx, warehouseID)
	if err != nil {
		return nil, apperrors.NewInternalError("Failed to get warehouse", err)
	}
	if warehouse == nil {
		return nil, apperrors.NewNotFoundError("Warehouse not found")
	}

	return warehouse.ToResponse(), nil
}

// GetAllWarehouses retrieves all warehouses
func (uc *WarehouseUsecase) GetAllWarehouses(ctx context.Context) ([]*domain.WarehouseResponse, error) {
	warehouses, err := uc.warehouseRepo.GetAll(ctx)
	if err != nil {
		return nil, apperrors.NewInternalError("Failed to get warehouses", err)
	}

	responses := make([]*domain.WarehouseResponse, len(warehouses))
	for i, warehouse := range warehouses {
		responses[i] = warehouse.ToResponse()
	}

	return responses, nil
}

// UpdateWarehouse updates a warehouse
func (uc *WarehouseUsecase) UpdateWarehouse(ctx context.Context, warehouseID string, req domain.UpdateWarehouseRequest) (*domain.WarehouseResponse, error) {
	warehouse, err := uc.warehouseRepo.GetByID(ctx, warehouseID)
	if err != nil {
		return nil, apperrors.NewInternalError("Failed to get warehouse", err)
	}
	if warehouse == nil {
		return nil, apperrors.NewNotFoundError("Warehouse not found")
	}

	// Update fields if provided
	if req.Name != nil {
		warehouse.Name = *req.Name
	}
	if req.Location != nil {
		warehouse.Location = *req.Location
	}
	if req.Address != nil {
		warehouse.Address = *req.Address
	}
	if req.City != nil {
		warehouse.City = *req.City
	}
	if req.Country != nil {
		warehouse.Country = *req.Country
	}
	if req.IsActive != nil {
		warehouse.IsActive = *req.IsActive
	}

	if err := uc.warehouseRepo.Update(ctx, warehouse); err != nil {
		return nil, apperrors.NewInternalError("Failed to update warehouse", err)
	}

	return warehouse.ToResponse(), nil
}

// DeleteWarehouse deletes a warehouse
func (uc *WarehouseUsecase) DeleteWarehouse(ctx context.Context, warehouseID string) error {
	warehouse, err := uc.warehouseRepo.GetByID(ctx, warehouseID)
	if err != nil {
		return apperrors.NewInternalError("Failed to get warehouse", err)
	}
	if warehouse == nil {
		return apperrors.NewNotFoundError("Warehouse not found")
	}

	if err := uc.warehouseRepo.Delete(ctx, warehouseID); err != nil {
		return apperrors.NewInternalError("Failed to delete warehouse", err)
	}

	return nil
}
