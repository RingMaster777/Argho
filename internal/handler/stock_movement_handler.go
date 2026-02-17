package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/rashik-mahmud/argho/internal/domain"
	"github.com/rashik-mahmud/argho/internal/usecase"
	apperrors "github.com/rashik-mahmud/argho/pkg/errors"
	"github.com/rashik-mahmud/argho/pkg/pagination"
)

// StockMovementHandler handles stock movement-related HTTP requests
type StockMovementHandler struct {
	usecase   *usecase.StockMovementUsecase
	validator *validator.Validate
}

// NewStockMovementHandler creates a new stock movement handler
func NewStockMovementHandler(uc *usecase.StockMovementUsecase, v *validator.Validate) *StockMovementHandler {
	return &StockMovementHandler{
		usecase:   uc,
		validator: v,
	}
}

// CreateStockMovement creates a new stock movement
// @Summary Create a stock movement
// @Description Records a stock movement (in/out/adjust/return)
// @Tags Stock Movements
// @Accept json
// @Produce json
// @Param request body domain.CreateStockMovementRequest true "Stock movement data"
// @Success 201 {object} domain.StockMovementResponse
// @Failure 400 {object} apperrors.ErrorResponse
// @Router /api/v1/stock-movements [post]
func (h *StockMovementHandler) CreateStockMovement(c echo.Context) error {
	var req domain.CreateStockMovementRequest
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

	userID := c.Get("user_id").(string)
	movement, err := h.usecase.CreateStockMovement(c.Request().Context(), req, userID)
	if err != nil {
		appErr := err.(*apperrors.AppError)
		return c.JSON(appErr.Status, appErr.ToErrorResponse())
	}

	return c.JSON(http.StatusCreated, movement)
}

// GetStockMovement retrieves a stock movement by ID
// @Summary Get a stock movement
// @Description Gets a stock movement by its ID
// @Tags Stock Movements
// @Produce json
// @Param id path string true "Stock Movement ID"
// @Success 200 {object} domain.StockMovementResponse
// @Failure 404 {object} apperrors.ErrorResponse
// @Router /api/v1/stock-movements/{id} [get]
func (h *StockMovementHandler) GetStockMovement(c echo.Context) error {
	movementID := c.Param("id")

	movement, err := h.usecase.GetStockMovement(c.Request().Context(), movementID)
	if err != nil {
		appErr := err.(*apperrors.AppError)
		return c.JSON(appErr.Status, appErr.ToErrorResponse())
	}

	return c.JSON(http.StatusOK, movement)
}

// GetStockMovementsByProduct retrieves stock movements for a product
// @Summary Get stock movements by product
// @Description Gets all stock movements for a specific product
// @Tags Stock Movements
// @Produce json
// @Param product_id path string true "Product ID"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/products/{product_id}/movements [get]
func (h *StockMovementHandler) GetStockMovementsByProduct(c echo.Context) error {
	productID := c.Param("product_id")

	page := 1
	pageSize := 10

	if p := c.QueryParam("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}

	if ps := c.QueryParam("page_size"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil && parsed > 0 {
			pageSize = parsed
		}
	}

	offset := (page - 1) * pageSize
	movements, total, err := h.usecase.GetStockMovementsByProduct(c.Request().Context(), productID, pageSize, offset)
	if err != nil {
		appErr := err.(*apperrors.AppError)
		return c.JSON(appErr.Status, appErr.ToErrorResponse())
	}

	pag := pagination.NewPagination(page, pageSize, total)
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":       movements,
		"pagination": pag,
	})
}

// GetAllStockMovements retrieves all stock movements
// @Summary Get all stock movements
// @Description Gets all stock movements with pagination
// @Tags Stock Movements
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/stock-movements [get]
func (h *StockMovementHandler) GetAllStockMovements(c echo.Context) error {
	page := 1
	pageSize := 10

	if p := c.QueryParam("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}

	if ps := c.QueryParam("page_size"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil && parsed > 0 {
			pageSize = parsed
		}
	}

	offset := (page - 1) * pageSize
	movements, total, err := h.usecase.GetAllStockMovements(c.Request().Context(), pageSize, offset)
	if err != nil {
		appErr := err.(*apperrors.AppError)
		return c.JSON(appErr.Status, appErr.ToErrorResponse())
	}

	pag := pagination.NewPagination(page, pageSize, total)
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":       movements,
		"pagination": pag,
	})
}
