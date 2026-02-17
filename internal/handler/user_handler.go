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

// UserHandler handles user-related HTTP requests
type UserHandler struct {
	usecase   *usecase.UserUsecase
	validator *validator.Validate
}

// NewUserHandler creates a new user handler
func NewUserHandler(uc *usecase.UserUsecase, v *validator.Validate) *UserHandler {
	return &UserHandler{
		usecase:   uc,
		validator: v,
	}
}

// Register registers a new user
// @Summary Register a new user
// @Description Registers a new user account
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body domain.RegisterRequest true "User registration data"
// @Success 201 {object} domain.UserResponse
// @Failure 400 {object} apperrors.ErrorResponse
// @Failure 409 {object} apperrors.ErrorResponse
// @Router /api/v1/auth/register [post]
func (h *UserHandler) Register(c echo.Context) error {
	var req domain.RegisterRequest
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

	user, err := h.usecase.Register(c.Request().Context(), req)
	if err != nil {
		appErr := err.(*apperrors.AppError)
		return c.JSON(appErr.Status, appErr.ToErrorResponse())
	}

	return c.JSON(http.StatusCreated, user)
}

// Login authenticates a user and returns a JWT token
// @Summary Login user
// @Description Authenticates a user and returns a JWT token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body domain.LoginRequest true "User login credentials"
// @Success 200 {object} domain.LoginResponse
// @Failure 400 {object} apperrors.ErrorResponse
// @Failure 401 {object} apperrors.ErrorResponse
// @Router /api/v1/auth/login [post]
func (h *UserHandler) Login(c echo.Context) error {
	var req domain.LoginRequest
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

	response, err := h.usecase.Login(c.Request().Context(), req)
	if err != nil {
		appErr := err.(*apperrors.AppError)
		return c.JSON(appErr.Status, appErr.ToErrorResponse())
	}

	return c.JSON(http.StatusOK, response)
}

// GetUser retrieves a user by ID
// @Summary Get a user
// @Description Gets a user by their ID
// @Tags Users
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} domain.UserResponse
// @Failure 404 {object} apperrors.ErrorResponse
// @Router /api/v1/users/{id} [get]
func (h *UserHandler) GetUser(c echo.Context) error {
	userID := c.Param("id")

	user, err := h.usecase.GetUser(c.Request().Context(), userID)
	if err != nil {
		appErr := err.(*apperrors.AppError)
		return c.JSON(appErr.Status, appErr.ToErrorResponse())
	}

	return c.JSON(http.StatusOK, user)
}

// GetAllUsers retrieves all users
// @Summary Get all users
// @Description Gets all users with pagination
// @Tags Users
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/users [get]
func (h *UserHandler) GetAllUsers(c echo.Context) error {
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
	users, total, err := h.usecase.GetAllUsers(c.Request().Context(), pageSize, offset)
	if err != nil {
		appErr := err.(*apperrors.AppError)
		return c.JSON(appErr.Status, appErr.ToErrorResponse())
	}

	pag := pagination.NewPagination(page, pageSize, total)
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":       users,
		"pagination": pag,
	})
}
