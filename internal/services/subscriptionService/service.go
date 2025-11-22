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
	ReadAllSubscriptions() ([]entities.SubscriptionResponse, error)
	ReadSubscriptionById(id string) (entities.SubscriptionResponse, error)
	UpdateSubscription(id string, subscription entities.SubscriptionRequest) (entities.SubscriptionResponse, error)
	DeleteSubscription(id string) error
	CalculateTotalPriceByUserIdAndServiceName(userId string, serviceName string) (entities.TotalPriceResponse, error)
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
		s.logger.Error("Invalid start_date format", zap.String("startDate", request.StartDate), zap.Error(err))
		return entities.SubscriptionResponse{}, err
	}

	var endDate *time.Time
	if request.EndDate != "" {
		parsedEnd, err := parseMonthYear(request.EndDate)
		if err != nil {
			s.logger.Error("Invalid end_date format", zap.String("endDate", request.EndDate), zap.Error(err))
			return entities.SubscriptionResponse{}, fmt.Errorf("invalid end_date format, expected MM-YYYY")
		}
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

func (s subscriptionService) ReadAllSubscriptions() ([]entities.SubscriptionResponse, error) {
	subscriptions, err := s.repo.ReadAllSubscriptions()
	if err != nil {
		s.logger.Error("Failed to read all subscriptions", zap.Error(err))
		return []entities.SubscriptionResponse{}, err
	}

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
	subscription, err := s.repo.ReadSubscriptionById(id)
	if err != nil {
		s.logger.Error("Failed to read subscription", zap.String("id", id), zap.Error(err))
		return entities.SubscriptionResponse{}, err
	}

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
	subscription := entities.Subscription{
		ServiceName: request.ServiceName,
		Price:       request.Price,
		UserId:      request.UserId,
	}

	if request.StartDate != "" {
		parsedStart, err := parseMonthYear(request.StartDate)
		if err != nil {
			s.logger.Error("Invalid start_date format", zap.String("startDate", request.StartDate), zap.Error(err))
			return entities.SubscriptionResponse{}, fmt.Errorf("invalid start_date format, expected MM-YYYY")
		}
		subscription.StartDate = parsedStart
	}

	if request.EndDate != "" {
		parsedEnd, err := parseMonthYear(request.EndDate)
		if err != nil {
			s.logger.Error("Invalid end_date format", zap.String("endDate", request.EndDate), zap.Error(err))
			return entities.SubscriptionResponse{}, fmt.Errorf("invalid end_date format, expected MM-YYYY")
		}
		subscription.EndDate = &parsedEnd
	}

	subscription, err := s.repo.UpdateSubscription(id, subscription)
	if err != nil {
		s.logger.Error("Failed to update subscription", zap.String("id", id), zap.Error(err))
		return entities.SubscriptionResponse{}, err
	}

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
	err := s.repo.DeleteSubscription(id)
	if err != nil {
		s.logger.Error("Failed to delete subscription", zap.String("id", id), zap.Error(err))
		return err
	}

	return nil
}

func (s subscriptionService) CalculateTotalPriceByUserIdAndServiceName(userId string, serviceName string) (entities.TotalPriceResponse, error) {
	totalPrice, err := s.repo.CalculateTotalPriceByUserIdAndServiceName(userId, serviceName)
	if err != nil {
		s.logger.Error("Failed to calculate total price", zap.String("userId", userId), zap.String("serviceName", serviceName), zap.Error(err))
		return entities.TotalPriceResponse{}, err
	}

	response := entities.TotalPriceResponse{
		TotalPrice:  totalPrice,
		UserId:      userId,
		ServiceName: serviceName,
	}

	return response, nil
}
