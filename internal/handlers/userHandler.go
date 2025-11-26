package handlers

import (
	"effective-mobile-task/internal/entities"
	"effective-mobile-task/internal/errs"
	"effective-mobile-task/internal/services/userService"
	"errors"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"net/http"
	"strconv"
)

type UserHandler struct {
	service userService.UserService
	logger  *zap.Logger
}

func NewUserHandler(service userService.UserService, logger *zap.Logger) *UserHandler {
	return &UserHandler{
		service: service,
		logger:  logger,
	}
}

// Post
// @Summary      Create a user
// @Description  Create a new user
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        user  body      entities.UserRequest  true  "User data"
// @Success      201   {object}  entities.UserResponse
// @Failure      400   {object}  map[string]string
// @Failure      500   {object}  map[string]string
// @Router       /users [post]
func (h UserHandler) Post(c echo.Context) error {
	var request entities.UserRequest
	if err := c.Bind(&request); err != nil {
		h.logger.Warn("Invalid request payload for user creation", zap.Error(err))
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	h.logger.Info("Creating user", zap.Any("request", request))
	user, err := h.service.CreateUser(request)
	if err != nil {
		h.logger.Error("Failed to create user", zap.Error(err), zap.Any("request", request))
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}

	h.logger.Info("User created successfully", zap.String("id", user.Id))
	return c.JSON(http.StatusCreated, user)
}

// List
// @Summary      List all users
// @Description  Get all users
// @Tags         users
// @Produce      json
// @Param        page  query     int  false  "Page number"    default(1)
// @Param        size  query     int  false  "Page size"      default(10)
// @Success      200  {array}   entities.UserResponse
// @Failure      500  {object}  map[string]string
// @Router       /users [get]
func (h UserHandler) List(c echo.Context) error {
	page, err := strconv.Atoi(c.QueryParam("page"))
	if err != nil || page < 1 {
		page = 1
	}
	size, err := strconv.Atoi(c.QueryParam("size"))
	if err != nil || size < 1 {
		size = 10
	}
	h.logger.Info("Listing users", zap.Int("page", page), zap.Int("size", size))

	users, err := h.service.ReadAllUsers(page, size)
	if err != nil {
		h.logger.Error("Failed to list users", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not get users"})
	}

	h.logger.Info("Users listed successfully", zap.Int("count", len(users)))
	return c.JSON(http.StatusOK, users)
}

// Get
// @Summary      Get user by ID
// @Description  Get user information by ID
// @Tags         users
// @Produce      json
// @Param        id   path      string  true  "User ID"
// @Success      200  {object}  entities.UserResponse
// @Failure      400  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /users/{id} [get]
func (h UserHandler) Get(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		h.logger.Warn("Empty user ID in get request")
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}

	h.logger.Info("Getting user by ID", zap.String("id", id))
	user, err := h.service.ReadUserById(id)
	if err != nil {
		if errors.Is(err, errs.ErrRecordNotFound) {
			h.logger.Warn("User not found", zap.String("id", id))
			return c.JSON(http.StatusNotFound, map[string]string{"error": "user not found"})
		}
		h.logger.Error("Failed to get user", zap.String("id", id), zap.Error(err))
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not get user"})
	}

	h.logger.Info("User retrieved successfully", zap.String("id", user.Id))
	return c.JSON(http.StatusOK, user)
}

// Patch
// @Summary      Update user
// @Description  Update user information
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id    path      string                 true  "User ID"
// @Param        user  body      entities.UserRequest   true  "User data"
// @Success      200   {object}  entities.UserResponse
// @Failure      400   {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /users/{id} [patch]
func (h UserHandler) Patch(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		h.logger.Warn("Empty user ID in update request")
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	var request entities.UserRequest
	if err := c.Bind(&request); err != nil {
		h.logger.Warn("Invalid request payload for update", zap.Error(err))
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	h.logger.Info("Updating user", zap.String("id", id), zap.Any("request", request))
	user, err := h.service.UpdateUser(id, request)
	if err != nil {
		if errors.Is(err, errs.ErrRecordNotFound) {
			h.logger.Warn("User not found for update", zap.String("id", id))
			return c.JSON(http.StatusNotFound, map[string]string{"error": "user not found"})
		}
		h.logger.Error("Failed to update user", zap.String("id", id), zap.Error(err))
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not update user"})
	}

	h.logger.Info("User updated successfully", zap.String("id", user.Id), zap.String("login", user.Login))
	return c.JSON(http.StatusOK, user)
}

// Delete
// @Summary      Delete user
// @Description  Delete a user by ID
// @Tags         users
// @Param        id   path      string  true  "User ID"
// @Success      204  "No Content"
// @Failure      400  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /users/{id} [delete]
func (h UserHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		h.logger.Warn("Empty user ID in delete request")
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	h.logger.Info("Deleting user", zap.String("id", id))
	err := h.service.DeleteUser(id)
	if err != nil {
		if errors.Is(err, errs.ErrRecordNotFound) {
			h.logger.Warn("User not found for delete", zap.String("id", id))
			return c.JSON(http.StatusNotFound, map[string]string{"error": "user not found"})
		}
		h.logger.Error("Failed to delete user", zap.String("id", id), zap.Error(err))
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not delete user"})
	}

	h.logger.Info("User deleted successfully", zap.String("id", id))
	return c.NoContent(http.StatusNoContent)
}
