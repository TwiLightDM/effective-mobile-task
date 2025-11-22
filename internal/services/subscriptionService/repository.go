package subscriptionService

import (
	"effective-mobile-task/internal/entities"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type SubscriptionRepository interface {
	CreateSubscription(subscription entities.Subscription) error
	ReadAllSubscriptions() ([]entities.Subscription, error)
	ReadSubscriptionById(id string) (entities.Subscription, error)
	UpdateSubscription(id string, subscription entities.Subscription) (entities.Subscription, error)
	DeleteSubscription(id string) error
	CalculateTotalPriceByUserIdAndServiceName(userId string, serviceName string) (int, error)
}

type subscriptionRepository struct {
	db     *gorm.DB
	logger *zap.Logger
}

func NewSubscriptionRepository(db *gorm.DB, logger *zap.Logger) SubscriptionRepository {
	return &subscriptionRepository{
		db:     db,
		logger: logger,
	}
}

func (r subscriptionRepository) CreateSubscription(subscription entities.Subscription) error {
	err := r.db.Create(&subscription).Error
	if err != nil {
		r.logger.Error("Failed to create subscription", zap.Any("subscription", subscription), zap.Error(err))
	}

	return err
}

func (r subscriptionRepository) ReadAllSubscriptions() ([]entities.Subscription, error) {
	var subscriptions []entities.Subscription
	err := r.db.Find(&subscriptions).Error
	if err != nil {
		r.logger.Error("Failed to read all subscriptions", zap.Error(err))
	}

	return subscriptions, err
}

func (r subscriptionRepository) ReadSubscriptionById(id string) (entities.Subscription, error) {
	var subscription entities.Subscription
	err := r.db.Where("id = ?", id).First(&subscription).Error
	if err != nil {
		r.logger.Error("Failed to read subscription by ID", zap.String("id", id), zap.Error(err))
	}

	return subscription, err
}

func (r subscriptionRepository) UpdateSubscription(id string, subscription entities.Subscription) (entities.Subscription, error) {
	var updatedSubscription entities.Subscription
	err := r.db.Model(&entities.Subscription{}).
		Where("id = ?", id).
		Updates(subscription).
		Scan(&updatedSubscription).Error

	if err != nil {
		r.logger.Error("Failed to update subscription", zap.String("id", id), zap.Error(err))
		return entities.Subscription{}, err
	}

	return updatedSubscription, nil
}

func (r subscriptionRepository) DeleteSubscription(id string) error {
	err := r.db.Delete(&entities.Subscription{}, "id = ?", id).Error
	if err != nil {
		r.logger.Error("Failed to delete subscription", zap.String("id", id), zap.Error(err))
	}

	return err
}

func (r subscriptionRepository) CalculateTotalPriceByUserIdAndServiceName(userId string, serviceName string) (int, error) {
	var total int
	err := r.db.
		Model(&entities.Subscription{}).
		Where("user_id = ? and service_name = ?", userId, serviceName).
		Select("COALESCE(SUM(price), 0)").
		Scan(&total).
		Error

	if err != nil {
		r.logger.Error("Failed to calculate total price", zap.String("userId", userId), zap.String("serviceName", serviceName), zap.Error(err))
	}

	return total, err
}
