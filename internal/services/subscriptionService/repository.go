package subscriptionService

import (
	"effective-mobile-task/internal/entities"
	"effective-mobile-task/internal/errs"
	"errors"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"time"
)

type SubscriptionRepository interface {
	CreateSubscription(subscription entities.Subscription) error
	ReadAllSubscriptions(limit, offset int) ([]entities.Subscription, error)
	ReadSubscriptionById(id string) (entities.Subscription, error)
	UpdateSubscription(id string, subscription entities.Subscription) (entities.Subscription, error)
	DeleteSubscription(id string) error
	CalculateTotalPriceByUserIdAndServiceName(userId, serviceName string, startDate, endDate time.Time) (int, error)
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
	if err := r.db.Create(&subscription).Error; err != nil {
		r.logger.Error("Failed to create subscription", zap.Any("subscription", subscription), zap.Error(err))
		return err
	}

	r.logger.Info("Subscription created successfully", zap.String("id", subscription.Id), zap.String("userId", subscription.UserId))
	return nil
}

func (r subscriptionRepository) ReadAllSubscriptions(limit, offset int) ([]entities.Subscription, error) {
	var subscriptions []entities.Subscription
	if err := r.db.Limit(limit).Offset(offset).Find(&subscriptions).Error; err != nil {
		r.logger.Error("Failed to read all subscriptions", zap.Int("limit", limit), zap.Int("offset", offset), zap.Error(err))
		return nil, err
	}

	r.logger.Debug("Subscriptions retrieved", zap.Int("count", len(subscriptions)), zap.Int("limit", limit), zap.Int("offset", offset))
	return subscriptions, nil
}

func (r subscriptionRepository) ReadSubscriptionById(id string) (entities.Subscription, error) {
	var subscription entities.Subscription
	err := r.db.Where("id = ?", id).First(&subscription).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			r.logger.Warn("Subscription not found", zap.String("id", id))
			return entities.Subscription{}, errs.ErrRecordNotFound
		}

		r.logger.Error("Failed to read subscription by ID", zap.String("id", id), zap.Error(err))
		return entities.Subscription{}, err
	}

	r.logger.Debug("Subscription retrieved by ID", zap.String("id", id), zap.String("userId", subscription.UserId))
	return subscription, nil
}

func (r subscriptionRepository) UpdateSubscription(id string, subscription entities.Subscription) (entities.Subscription, error) {
	var updatedSubscription entities.Subscription
	err := r.db.Model(&entities.Subscription{}).
		Where("id = ?", id).
		Updates(subscription).
		Scan(&updatedSubscription).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			r.logger.Warn("Subscription not found for update", zap.String("id", id))
			return entities.Subscription{}, errs.ErrRecordNotFound
		}

		r.logger.Error("Failed to update subscription", zap.String("id", id), zap.Error(err))
		return entities.Subscription{}, err
	}

	r.logger.Info("Subscription updated successfully", zap.String("id", id))
	return updatedSubscription, nil
}

func (r subscriptionRepository) DeleteSubscription(id string) error {
	err := r.db.Delete(&entities.Subscription{}, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			r.logger.Warn("Subscription not found for deletion", zap.String("id", id))
			return errs.ErrRecordNotFound
		}

		r.logger.Error("Failed to delete subscription", zap.String("id", id), zap.Error(err))
		return err
	}

	r.logger.Info("Subscription deleted successfully", zap.String("id", id))
	return nil
}

func (r subscriptionRepository) CalculateTotalPriceByUserIdAndServiceName(userId, serviceName string, startDate, endDate time.Time) (int, error) {
	var total int
	err := r.db.Model(&entities.Subscription{}).
		Where("user_id = ? and service_name = ? and start_date >= ? and end_date <= ?", userId, serviceName, startDate, endDate).
		Select("COALESCE(SUM(price), 0)").
		Scan(&total).
		Error

	if err != nil {
		r.logger.Error("Failed to calculate total price", zap.String("userId", userId), zap.String("serviceName", serviceName), zap.Error(err))
		return 0, err
	}

	r.logger.Info("Total price calculated successfully", zap.String("userId", userId), zap.String("serviceName", serviceName), zap.Int("totalPrice", total))
	return total, nil
}
