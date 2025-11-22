package handlers

import (
	"effective-mobile-task/internal/entities"
	"effective-mobile-task/internal/services/subscriptionService"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
	"net/http"
)

type SubscriptionHandler struct {
	service subscriptionService.SubscriptionService
	logger  *zap.Logger
}

func NewSubscriptionHandler(service subscriptionService.SubscriptionService, logger *zap.Logger) *SubscriptionHandler {
	return &SubscriptionHandler{
		service: service,
		logger:  logger,
	}
}

// Post
// @Summary      Create a subscription
// @Description  Create a new subscription
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        subscription  body      entities.SubscriptionRequest  true  "Subscription data"
// @Success      201           {object}  entities.SubscriptionResponse
// @Failure      400           {object}  map[string]string
// @Router       /subscriptions [post]
func (h SubscriptionHandler) Post(c echo.Context) error {
	var request entities.SubscriptionRequest
	if err := c.Bind(&request); err != nil {
		h.logger.Warn("Invalid request body for creating subscription", zap.Error(err))
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	h.logger.Info("Creating subscription", zap.Any("request", request))
	subscription, err := h.service.CreateSubscription(request)
	if err != nil {
		h.logger.Error("Failed to create subscription", zap.Error(err))
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "internal server error"})
	}

	h.logger.Info("Subscription created successfully", zap.Any("subscription", subscription))
	return c.JSON(http.StatusCreated, subscription)
}

// List
// @Summary      List all subscriptions
// @Description  Get all subscriptions
// @Tags         subscriptions
// @Produce      json
// @Success      200  {array}   entities.SubscriptionResponse
// @Failure      500  {object}  map[string]string
// @Router       /subscriptions [get]
func (h SubscriptionHandler) List(c echo.Context) error {
	h.logger.Info("Listing all subscriptions")
	subscriptions, err := h.service.ReadAllSubscriptions()
	if err != nil {
		h.logger.Error("Failed to list subscriptions", zap.Error(err))
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not get subscriptions"})
	}

	h.logger.Info("Subscriptions listed successfully", zap.Int("count", len(subscriptions)))
	return c.JSON(http.StatusOK, subscriptions)
}

// Get
// @Summary      Get subscription by ID
// @Description  Get subscription by its ID
// @Tags         subscriptions
// @Produce      json
// @Param        id   path      string  true  "Subscription ID"
// @Success      200  {object}  entities.SubscriptionResponse
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /subscriptions/{id} [get]
func (h SubscriptionHandler) Get(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		h.logger.Warn("Invalid subscription ID")
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}

	h.logger.Info("Getting subscription by ID", zap.String("id", id))
	subscription, err := h.service.ReadSubscriptionById(id)
	if err != nil {
		h.logger.Error("Failed to get subscription", zap.String("id", id), zap.Error(err))
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not get subscription"})
	}

	h.logger.Info("Subscription retrieved successfully", zap.Any("subscription", subscription))
	return c.JSON(http.StatusOK, subscription)
}

// Patch
// @Summary      Update subscription
// @Description  Update subscription data
// @Tags         subscriptions
// @Accept       json
// @Produce      json
// @Param        id           path      string                     true  "Subscription ID"
// @Param        subscription body      entities.SubscriptionRequest true  "Subscription data"
// @Success      200          {object}  entities.SubscriptionResponse
// @Failure      400          {object}  map[string]string
// @Router       /subscriptions/{id} [patch]
func (h SubscriptionHandler) Patch(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		h.logger.Warn("Invalid subscription ID for update")
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	var request entities.SubscriptionRequest
	if err := c.Bind(&request); err != nil {
		h.logger.Warn("Invalid request body for updating subscription", zap.Error(err))
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	h.logger.Info("Updating subscription", zap.String("id", id), zap.Any("request", request))
	subscription, err := h.service.UpdateSubscription(id, request)
	if err != nil {
		h.logger.Error("Failed to update subscription", zap.String("id", id), zap.Error(err))
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "could not update subscription"})
	}

	h.logger.Info("Subscription updated successfully", zap.Any("subscription", subscription))
	return c.JSON(http.StatusOK, subscription)
}

// Delete
// @Summary      Delete subscription
// @Description  Delete subscription by ID
// @Tags         subscriptions
// @Param        id   path      string  true  "Subscription ID"
// @Success      204  "No Content"
// @Failure      400  {object}  map[string]string
// @Router       /subscriptions/{id} [delete]
func (h SubscriptionHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		h.logger.Warn("Invalid subscription ID for deletion")
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	h.logger.Info("Deleting subscription", zap.String("id", id))
	err := h.service.DeleteSubscription(id)
	if err != nil {
		h.logger.Error("Failed to delete subscription", zap.String("id", id), zap.Error(err))
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "could not delete subscription"})
	}

	h.logger.Info("Subscription deleted successfully", zap.String("id", id))
	return c.NoContent(http.StatusNoContent)
}

// CalculateTotalPriceByUserIdAndServiceName
// @Summary      Calculate total price
// @Description  Calculate total price of subscriptions for a given user and service
// @Tags         subscriptions
// @Produce      json
// @Param        user_id       path      string  true  "User ID"
// @Param        service_name  path      string  true  "Service name"
// @Success      200           {object}  entities.TotalPriceResponse
// @Failure      400           {object}  map[string]string
// @Failure      500           {object}  map[string]string
// @Router       /subscriptions/{user_id}/{service_name}/total [get]
func (h SubscriptionHandler) CalculateTotalPriceByUserIdAndServiceName(c echo.Context) error {
	userId := c.Param("user_id")
	serviceName := c.Param("service_name")

	if userId == "" || serviceName == "" {
		h.logger.Warn("Invalid parameters for total price calculation", zap.String("userId", userId), zap.String("serviceName", serviceName))
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid user_id or service_name"})
	}

	h.logger.Info("Calculating total price", zap.String("userId", userId), zap.String("serviceName", serviceName))
	response, err := h.service.CalculateTotalPriceByUserIdAndServiceName(userId, serviceName)
	if err != nil {
		h.logger.Error("Failed to calculate total price", zap.String("userId", userId), zap.String("serviceName", serviceName), zap.Error(err))
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not calculate total price"})
	}

	h.logger.Info("Total price calculated successfully", zap.Any("response", response))
	return c.JSON(http.StatusOK, response)
}
