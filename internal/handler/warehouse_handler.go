package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/rashik-mahmud/argho/internal/domain"
	"github.com/rashik-mahmud/argho/internal/usecase"
	apperrors "github.com/rashik-mahmud/argho/pkg/errors"
)

// WarehouseHandler handles warehouse-related HTTP requests
type WarehouseHandler struct {
	usecase   *usecase.WarehouseUsecase
	validator *validator.Validate
}

// NewWarehouseHandler creates a new warehouse handler
func NewWarehouseHandler(uc *usecase.WarehouseUsecase, v *validator.Validate) *WarehouseHandler {
	return &WarehouseHandler{
		usecase:   uc,
		validator: v,
	}
}

// CreateWarehouse creates a new warehouse
// @Summary Create a new warehouse
// @Description Creates a new warehouse in the system
// @Tags Warehouses
// @Accept json
// @Produce json
// @Param request body domain.CreateWarehouseRequest true "Warehouse data"
// @Success 201 {object} domain.WarehouseResponse
// @Failure 400 {object} apperrors.ErrorResponse
// @Router /api/v1/warehouses [post]
func (h *WarehouseHandler) CreateWarehouse(c echo.Context) error {
	var req domain.CreateWarehouseRequest
	if err := json.NewDecoder(c.Request().Body).Decode(&req); err != nil {
		return c.JSON(http.StatusBadRequest, apperrors.ErrorResponse{
			Code:    apperrors.ErrCodeInvalidInput,
			Message: "Invalid request body",
			Details: err.Error(),
		})
	}

	// Validate request
	if err := h.validator.Struct(req); err != nil {
		return c.JSON(http.StatusBadRequest, apperrors.ErrorResponse{
			Code:    apperrors.ErrCodeValidation,
			Message: "Validation failed",
			Details: err.Error(),
		})
	}

	warehouse, err := h.usecase.CreateWarehouse(c.Request().Context(), req)
	if err != nil {
		appErr := err.(*apperrors.AppError)
		return c.JSON(appErr.Status, appErr.ToErrorResponse())
	}

	return c.JSON(http.StatusCreated, warehouse)
}

// GetWarehouse retrieves a warehouse by ID
// @Summary Get a warehouse
// @Description Gets a warehouse by its ID
// @Tags Warehouses
// @Produce json
// @Param id path string true "Warehouse ID"
// @Success 200 {object} domain.WarehouseResponse
// @Failure 404 {object} apperrors.ErrorResponse
// @Router /api/v1/warehouses/{id} [get]
func (h *WarehouseHandler) GetWarehouse(c echo.Context) error {
	warehouseID := c.Param("id")

	warehouse, err := h.usecase.GetWarehouse(c.Request().Context(), warehouseID)
	if err != nil {
		appErr := err.(*apperrors.AppError)
		return c.JSON(appErr.Status, appErr.ToErrorResponse())
	}

	return c.JSON(http.StatusOK, warehouse)
}

// GetAllWarehouses retrieves all warehouses
// @Summary Get all warehouses
// @Description Gets all warehouses in the system
// @Tags Warehouses
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/warehouses [get]
func (h *WarehouseHandler) GetAllWarehouses(c echo.Context) error {
	warehouses, err := h.usecase.GetAllWarehouses(c.Request().Context())
	if err != nil {
		appErr := err.(*apperrors.AppError)
		return c.JSON(appErr.Status, appErr.ToErrorResponse())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data": warehouses,
	})
}

// UpdateWarehouse updates a warehouse
// @Summary Update a warehouse
// @Description Updates an existing warehouse
// @Tags Warehouses
// @Accept json
// @Produce json
// @Param id path string true "Warehouse ID"
// @Param request body domain.UpdateWarehouseRequest true "Warehouse update data"
// @Success 200 {object} domain.WarehouseResponse
// @Failure 404 {object} apperrors.ErrorResponse
// @Router /api/v1/warehouses/{id} [put]
func (h *WarehouseHandler) UpdateWarehouse(c echo.Context) error {
	warehouseID := c.Param("id")

	var req domain.UpdateWarehouseRequest
	if err := json.NewDecoder(c.Request().Body).Decode(&req); err != nil {
		return c.JSON(http.StatusBadRequest, apperrors.ErrorResponse{
			Code:    apperrors.ErrCodeInvalidInput,
			Message: "Invalid request body",
			Details: err.Error(),
		})
	}

	warehouse, err := h.usecase.UpdateWarehouse(c.Request().Context(), warehouseID, req)
	if err != nil {
		appErr := err.(*apperrors.AppError)
		return c.JSON(appErr.Status, appErr.ToErrorResponse())
	}

	return c.JSON(http.StatusOK, warehouse)
}

// DeleteWarehouse deletes a warehouse
// @Summary Delete a warehouse
// @Description Deletes a warehouse from the system
// @Tags Warehouses
// @Param id path string true "Warehouse ID"
// @Success 204
// @Failure 404 {object} apperrors.ErrorResponse
// @Router /api/v1/warehouses/{id} [delete]
func (h *WarehouseHandler) DeleteWarehouse(c echo.Context) error {
	warehouseID := c.Param("id")

	if err := h.usecase.DeleteWarehouse(c.Request().Context(), warehouseID); err != nil {
		appErr := err.(*apperrors.AppError)
		return c.JSON(appErr.Status, appErr.ToErrorResponse())
	}

	return c.NoContent(http.StatusNoContent)
}
