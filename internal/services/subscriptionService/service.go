package subscriptionService

import (
	"effective-mobile-task/internal/entities"
	"fmt"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"time"
)

type SubscriptionService interface {
	CreateSubscription(subscription entities.SubscriptionRequest) (entities.SubscriptionResponse, error)
	ReadAllSubscriptions(page, size int) ([]entities.SubscriptionResponse, error)
	ReadSubscriptionById(id string) (entities.SubscriptionResponse, error)
	UpdateSubscription(id string, subscription entities.SubscriptionRequest) (entities.SubscriptionResponse, error)
	DeleteSubscription(id string) error
	CalculateTotalPriceByUserIdAndServiceName(userId, serviceName, startDate, endDate string) (entities.TotalPriceResponse, error)
}

type subscriptionService struct {
	repo   SubscriptionRepository
	logger *zap.Logger
}

func NewSubscriptionService(repo SubscriptionRepository, logger *zap.Logger) SubscriptionService {
	return &subscriptionService{
		repo:   repo,
		logger: logger,
	}
}

func (s subscriptionService) CreateSubscription(request entities.SubscriptionRequest) (entities.SubscriptionResponse, error) {
	startDate, err := parseMonthYear(request.StartDate)
	if err != nil {
		s.logger.Warn("Invalid start_date format received", zap.String("startDate", request.StartDate))
		return entities.SubscriptionResponse{}, err
	}
	s.logger.Debug("Parsed start date", zap.Time("startDate", startDate))

	var endDate *time.Time
	if request.EndDate != "" {
		parsedEnd, err := parseMonthYear(request.EndDate)
		if err != nil {
			s.logger.Warn("Invalid end_date format received", zap.String("endDate", request.EndDate))
			return entities.SubscriptionResponse{}, fmt.Errorf("invalid end_date format, expected MM-YYYY")
		}
		s.logger.Debug("Parsed end date", zap.Time("endDate", parsedEnd))
		endDate = &parsedEnd
	}

	subscription := entities.Subscription{
		Id:          uuid.NewString(),
		ServiceName: request.ServiceName,
		Price:       request.Price,
		StartDate:   startDate,
		UserId:      request.UserId,
		EndDate:     endDate,
	}

	err = s.repo.CreateSubscription(subscription)
	if err != nil {
		s.logger.Error("Failed to create subscription", zap.Any("subscription", subscription), zap.Error(err))
		return entities.SubscriptionResponse{}, err
	}

	s.logger.Info("Subscription created successfully", zap.String("id", subscription.Id), zap.String("userId", subscription.UserId))

	response := entities.SubscriptionResponse{
		Id:          subscription.Id,
		ServiceName: subscription.ServiceName,
		Price:       subscription.Price,
		StartDate:   subscription.StartDate.Format("01-2006"),
		UserId:      subscription.UserId,
	}
	if subscription.EndDate != nil {
		response.EndDate = subscription.EndDate.Format("01-2006")
	}

	return response, nil
}

func (s subscriptionService) ReadAllSubscriptions(page, size int) ([]entities.SubscriptionResponse, error) {
	offset := (page - 1) * size
	s.logger.Debug("Reading subscriptions", zap.Int("page", page), zap.Int("size", size))

	subscriptions, err := s.repo.ReadAllSubscriptions(size, offset)
	if err != nil {
		s.logger.Error("Failed to read all subscriptions", zap.Error(err))
		return nil, err
	}

	s.logger.Info("Subscriptions retrieved successfully", zap.Int("count", len(subscriptions)))
	response := make([]entities.SubscriptionResponse, 0, len(subscriptions))
	for _, subscription := range subscriptions {
		res := entities.SubscriptionResponse{
			Id:          subscription.Id,
			ServiceName: subscription.ServiceName,
			Price:       subscription.Price,
			StartDate:   subscription.StartDate.Format("01-2006"),
			UserId:      subscription.UserId,
		}

		if subscription.EndDate != nil {
			res.EndDate = subscription.EndDate.Format("01-2006")
		}
		response = append(response, res)
	}

	return response, nil
}

func (s subscriptionService) ReadSubscriptionById(id string) (entities.SubscriptionResponse, error) {
	s.logger.Debug("Reading subscription by ID", zap.String("id", id))
	subscription, err := s.repo.ReadSubscriptionById(id)
	if err != nil {
		s.logger.Error("Failed to read subscription", zap.String("id", id), zap.Error(err))
		return entities.SubscriptionResponse{}, err
	}

	s.logger.Info("Subscription retrieved", zap.String("id", id))
	response := entities.SubscriptionResponse{
		Id:          subscription.Id,
		ServiceName: subscription.ServiceName,
		Price:       subscription.Price,
		StartDate:   subscription.StartDate.Format("01-2006"),
		UserId:      subscription.UserId,
	}

	if subscription.EndDate != nil {
		response.EndDate = subscription.EndDate.Format("01-2006")
	}

	return response, nil
}

func (s subscriptionService) UpdateSubscription(id string, request entities.SubscriptionRequest) (entities.SubscriptionResponse, error) {
	s.logger.Debug("Updating subscription", zap.String("id", id), zap.Any("request", request))

	subscription := entities.Subscription{
		ServiceName: request.ServiceName,
		Price:       request.Price,
		UserId:      request.UserId,
	}

	if request.StartDate != "" {
		parsedStart, err := parseMonthYear(request.StartDate)
		if err != nil {
			s.logger.Warn("Invalid start_date format", zap.String("startDate", request.StartDate))
			return entities.SubscriptionResponse{}, fmt.Errorf("invalid start_date format, expected MM-YYYY")
		}
		subscription.StartDate = parsedStart
	}

	if request.EndDate != "" {
		parsedEnd, err := parseMonthYear(request.EndDate)
		if err != nil {
			s.logger.Warn("Invalid end_date format", zap.String("endDate", request.EndDate))
			return entities.SubscriptionResponse{}, fmt.Errorf("invalid end_date format, expected MM-YYYY")
		}
		subscription.EndDate = &parsedEnd
	}

	subscription, err := s.repo.UpdateSubscription(id, subscription)
	if err != nil {
		s.logger.Error("Failed to update subscription", zap.String("id", id), zap.Error(err))
		return entities.SubscriptionResponse{}, err
	}

	s.logger.Info("Subscription updated successfully", zap.String("id", id))
	response := entities.SubscriptionResponse{
		Id:          subscription.Id,
		ServiceName: subscription.ServiceName,
		Price:       subscription.Price,
		StartDate:   subscription.StartDate.Format("01-2006"),
		UserId:      subscription.UserId,
	}

	if subscription.EndDate != nil {
		response.EndDate = subscription.EndDate.Format("01-2006")
	}

	return response, nil
}

func (s subscriptionService) DeleteSubscription(id string) error {
	s.logger.Debug("Deleting subscription", zap.String("id", id))
	if err := s.repo.DeleteSubscription(id); err != nil {
		s.logger.Error("Failed to delete subscription", zap.String("id", id), zap.Error(err))
		return err
	}
	s.logger.Info("Subscription deleted successfully", zap.String("id", id))
	return nil
}

func (s subscriptionService) CalculateTotalPriceByUserIdAndServiceName(userId, serviceName, startDateStr, endDateStr string) (entities.TotalPriceResponse, error) {
	s.logger.Debug("Calculating total price",
		zap.String("userId", userId),
		zap.String("serviceName", serviceName),
		zap.String("startDateStr", startDateStr),
		zap.String("endDateStr", endDateStr))

	startDate, err := parseMonthYear(startDateStr)
	if err != nil {
		s.logger.Warn("Invalid start_date format", zap.String("startDate", startDateStr))
		return entities.TotalPriceResponse{}, err
	}

	endDate, err := parseMonthYear(endDateStr)
	if err != nil {
		s.logger.Warn("Invalid end_date format", zap.String("endDate", endDateStr))
		return entities.TotalPriceResponse{}, err
	}

	totalPrice, err := s.repo.CalculateTotalPriceByUserIdAndServiceName(userId, serviceName, startDate, endDate)
	if err != nil {
		s.logger.Error("Failed to calculate total price", zap.String("userId", userId), zap.String("serviceName", serviceName), zap.Error(err))
		return entities.TotalPriceResponse{}, err
	}

	s.logger.Info("Total price calculated", zap.String("userId", userId), zap.String("serviceName", serviceName), zap.Int("totalPrice", totalPrice))
	return entities.TotalPriceResponse{
		TotalPrice:  totalPrice,
		UserId:      userId,
		ServiceName: serviceName,
	}, nil
}
