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

// ProductHandler handles product-related HTTP requests
type ProductHandler struct {
	usecase   *usecase.ProductUsecase
	validator *validator.Validate
}

// NewProductHandler creates a new product handler
func NewProductHandler(uc *usecase.ProductUsecase, v *validator.Validate) *ProductHandler {
	return &ProductHandler{
		usecase:   uc,
		validator: v,
	}
}

// CreateProduct creates a new product
// @Summary Create a new product
// @Description Creates a new product in the inventory system
// @Tags Products
// @Accept json
// @Produce json
// @Param request body domain.CreateProductRequest true "Product data"
// @Success 201 {object} domain.ProductResponse
// @Failure 400 {object} apperrors.ErrorResponse
// @Failure 409 {object} apperrors.ErrorResponse
// @Router /api/v1/products [post]
func (h *ProductHandler) CreateProduct(c echo.Context) error {
	var req domain.CreateProductRequest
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

	product, err := h.usecase.CreateProduct(c.Request().Context(), req)
	if err != nil {
		appErr := err.(*apperrors.AppError)
		return c.JSON(appErr.Status, appErr.ToErrorResponse())
	}

	return c.JSON(http.StatusCreated, product)
}

// GetProduct retrieves a product by ID
// @Summary Get a product
// @Description Gets a product by its ID
// @Tags Products
// @Produce json
// @Param id path string true "Product ID"
// @Success 200 {object} domain.ProductResponse
// @Failure 404 {object} apperrors.ErrorResponse
// @Router /api/v1/products/{id} [get]
func (h *ProductHandler) GetProduct(c echo.Context) error {
	productID := c.Param("id")

	product, err := h.usecase.GetProduct(c.Request().Context(), productID)
	if err != nil {
		appErr := err.(*apperrors.AppError)
		return c.JSON(appErr.Status, appErr.ToErrorResponse())
	}

	return c.JSON(http.StatusOK, product)
}

// GetAllProducts retrieves all products
// @Summary Get all products
// @Description Gets all products with pagination
// @Tags Products
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/products [get]
func (h *ProductHandler) GetAllProducts(c echo.Context) error {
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
	products, total, err := h.usecase.GetAllProducts(c.Request().Context(), pageSize, offset)
	if err != nil {
		appErr := err.(*apperrors.AppError)
		return c.JSON(appErr.Status, appErr.ToErrorResponse())
	}

	pag := pagination.NewPagination(page, pageSize, total)
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":       products,
		"pagination": pag,
	})
}

// UpdateProduct updates a product
// @Summary Update a product
// @Description Updates an existing product
// @Tags Products
// @Accept json
// @Produce json
// @Param id path string true "Product ID"
// @Param request body domain.UpdateProductRequest true "Product update data"
// @Success 200 {object} domain.ProductResponse
// @Failure 404 {object} apperrors.ErrorResponse
// @Router /api/v1/products/{id} [put]
func (h *ProductHandler) UpdateProduct(c echo.Context) error {
	productID := c.Param("id")

	var req domain.UpdateProductRequest
	if err := json.NewDecoder(c.Request().Body).Decode(&req); err != nil {
		return c.JSON(http.StatusBadRequest, apperrors.ErrorResponse{
			Code:    apperrors.ErrCodeInvalidInput,
			Message: "Invalid request body",
			Details: err.Error(),
		})
	}

	product, err := h.usecase.UpdateProduct(c.Request().Context(), productID, req)
	if err != nil {
		appErr := err.(*apperrors.AppError)
		return c.JSON(appErr.Status, appErr.ToErrorResponse())
	}

	return c.JSON(http.StatusOK, product)
}

// DeleteProduct deletes a product
// @Summary Delete a product
// @Description Deletes a product from the system
// @Tags Products
// @Param id path string true "Product ID"
// @Success 204
// @Failure 404 {object} apperrors.ErrorResponse
// @Router /api/v1/products/{id} [delete]
func (h *ProductHandler) DeleteProduct(c echo.Context) error {
	productID := c.Param("id")

	if err := h.usecase.DeleteProduct(c.Request().Context(), productID); err != nil {
		appErr := err.(*apperrors.AppError)
		return c.JSON(appErr.Status, appErr.ToErrorResponse())
	}

	return c.NoContent(http.StatusNoContent)
}

// GetProductsByWarehouse retrieves products by warehouse
// @Summary Get products by warehouse
// @Description Gets all products in a specific warehouse
// @Tags Products
// @Produce json
// @Param warehouse_id path string true "Warehouse ID"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/warehouses/{warehouse_id}/products [get]
func (h *ProductHandler) GetProductsByWarehouse(c echo.Context) error {
	warehouseID := c.Param("warehouse_id")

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
	products, total, err := h.usecase.GetProductsByWarehouse(c.Request().Context(), warehouseID, pageSize, offset)
	if err != nil {
		appErr := err.(*apperrors.AppError)
		return c.JSON(appErr.Status, appErr.ToErrorResponse())
	}

	pag := pagination.NewPagination(page, pageSize, total)
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":       products,
		"pagination": pag,
	})
}
