package userService

import (
	"effective-mobile-task/internal/entities"
	"effective-mobile-task/internal/errs"
	"errors"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type UserRepository interface {
	CreateUser(user entities.User) error
	ReadAllUsers(limit, offset int) ([]entities.User, error)
	ReadUserById(id string) (entities.User, error)
	UpdateUser(id string, user entities.User) (entities.User, error)
	DeleteUser(id string) error
}

type userRepository struct {
	db     *gorm.DB
	logger *zap.Logger
}

func NewUserRepository(db *gorm.DB, logger *zap.Logger) UserRepository {
	return &userRepository{
		db:     db,
		logger: logger,
	}
}

func (r userRepository) CreateUser(user entities.User) error {
	if err := r.db.Create(&user).Error; err != nil {
		r.logger.Error("Failed to create user", zap.Any("user", user), zap.Error(err))
		return err
	}

	r.logger.Info("User created successfully", zap.String("id", user.Id))
	return nil
}

func (r userRepository) ReadAllUsers(limit, offset int) ([]entities.User, error) {
	var users []entities.User
	if err := r.db.Limit(limit).Offset(offset).Find(&users).Error; err != nil {
		r.logger.Error("Failed to read all users", zap.Int("limit", limit), zap.Int("offset", offset), zap.Error(err))
		return nil, err
	}

	r.logger.Debug("Users retrieved", zap.Int("count", len(users)), zap.Int("limit", limit), zap.Int("offset", offset))
	return users, nil
}

func (r userRepository) ReadUserById(id string) (entities.User, error) {
	var user entities.User
	err := r.db.Where("id = ?", id).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			r.logger.Warn("User not found", zap.String("id", id))
			return entities.User{}, errs.ErrRecordNotFound
		}

		r.logger.Error("Failed to read user by ID", zap.String("id", id), zap.Error(err))
		return entities.User{}, err
	}

	r.logger.Debug("User retrieved by ID", zap.String("id", id))
	return user, nil
}

func (r userRepository) UpdateUser(id string, user entities.User) (entities.User, error) {
	var updatedUser entities.User
	err := r.db.Model(&entities.User{}).
		Where("id = ?", id).
		Updates(user).
		Scan(&updatedUser).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			r.logger.Warn("User not found for update", zap.String("id", id))
			return entities.User{}, errs.ErrRecordNotFound
		}

		r.logger.Error("Failed to update user", zap.String("id", id), zap.Error(err))
		return entities.User{}, err
	}

	r.logger.Info("User updated successfully", zap.String("id", id))
	return updatedUser, nil
}

func (r userRepository) DeleteUser(id string) error {
	err := r.db.Delete(&entities.User{}, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			r.logger.Warn("User not found for deletion", zap.String("id", id))
			return errs.ErrRecordNotFound
		}

		r.logger.Error("Failed to delete user", zap.String("id", id), zap.Error(err))
		return err
	}

	r.logger.Info("User deleted successfully", zap.String("id", id))
	return nil
}
