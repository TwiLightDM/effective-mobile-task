package handlers

import (
	"effective-mobile-task/internal/entities"
	"effective-mobile-task/internal/services/userService"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"net/http"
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
		h.logger.Error("Failed to bind request", zap.Error(err))
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	h.logger.Info("Creating user", zap.Any("request", request))
	user, err := h.service.CreateUser(request)
	if err != nil {
		h.logger.Error("Failed to create user", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}

	h.logger.Info("User created successfully", zap.Any("user", user))
	return c.JSON(http.StatusCreated, user)
}

// List
// @Summary      List all users
// @Description  Get all users
// @Tags         users
// @Produce      json
// @Success      200  {array}   entities.UserResponse
// @Failure      500  {object}  map[string]string
// @Router       /users [get]
func (h UserHandler) List(c echo.Context) error {
	h.logger.Info("Listing all users")
	users, err := h.service.ReadAllUsers()
	if err != nil {
		h.logger.Error("Failed to get users", zap.Error(err))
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
// @Failure      500  {object}  map[string]string
// @Router       /users/{id} [get]
func (h UserHandler) Get(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		h.logger.Warn("Invalid user ID")
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}

	h.logger.Info("Getting user by ID", zap.String("id", id))
	user, err := h.service.ReadUserById(id)
	if err != nil {
		h.logger.Error("Failed to get user", zap.String("id", id), zap.Error(err))
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not get user"})
	}

	h.logger.Info("User retrieved successfully", zap.Any("user", user))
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
// @Router       /users/{id} [patch]
func (h UserHandler) Patch(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		h.logger.Warn("Invalid request for update")
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	var request entities.UserRequest
	if err := c.Bind(&request); err != nil {
		h.logger.Error("Failed to bind update request", zap.Error(err))
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	h.logger.Info("Updating user", zap.String("id", id), zap.Any("request", request))
	user, err := h.service.UpdateUser(id, request)
	if err != nil {
		h.logger.Error("Failed to update user", zap.String("id", id), zap.Error(err))
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "could not update user"})
	}

	h.logger.Info("User updated successfully", zap.Any("user", user))
	return c.JSON(http.StatusOK, user)
}

// Delete
// @Summary      Delete user
// @Description  Delete a user by ID
// @Tags         users
// @Param        id   path      string  true  "User ID"
// @Success      204  "No Content"
// @Failure      400  {object}  map[string]string
// @Router       /users/{id} [delete]
func (h UserHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		h.logger.Warn("Invalid request for delete")
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	h.logger.Info("Deleting user", zap.String("id", id))
	err := h.service.DeleteUser(id)
	if err != nil {
		h.logger.Error("Failed to delete user", zap.String("id", id), zap.Error(err))
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "could not delete user"})
	}

	h.logger.Info("User deleted successfully", zap.String("id", id))
	return c.NoContent(http.StatusNoContent)
}
