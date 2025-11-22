package userService

import (
	"effective-mobile-task/internal/entities"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type UserRepository interface {
	CreateUser(user entities.User) error
	ReadAllUsers() ([]entities.User, error)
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
	err := r.db.Create(&user).Error
	if err != nil {
		r.logger.Error("Failed to create user in DB", zap.Any("user", user), zap.Error(err))
	}

	return err
}

func (r userRepository) ReadAllUsers() ([]entities.User, error) {
	r.logger.Info("Reading all users from DB")

	var users []entities.User
	err := r.db.Find(&users).Error
	if err != nil {
		r.logger.Error("Failed to read all users", zap.Error(err))
	}

	return users, err
}

func (r userRepository) ReadUserById(id string) (entities.User, error) {
	var user entities.User
	err := r.db.Where("id = ?", id).First(&user).Error
	if err != nil {
		r.logger.Error("Failed to read user by ID", zap.String("id", id), zap.Error(err))
	}

	return user, err
}

func (r userRepository) UpdateUser(id string, user entities.User) (entities.User, error) {
	var updatedUser entities.User
	err := r.db.Model(&entities.User{}).
		Where("id = ?", id).
		Updates(user).
		Scan(&updatedUser).Error

	if err != nil {
		r.logger.Error("Failed to update user", zap.String("id", id), zap.Error(err))
		return entities.User{}, err
	}

	return updatedUser, nil
}

func (r userRepository) DeleteUser(id string) error {
	r.logger.Info("Deleting user", zap.String("id", id))

	err := r.db.Delete(&entities.User{}, "id = ?", id).Error
	if err != nil {
		r.logger.Error("Failed to delete user", zap.String("id", id), zap.Error(err))
	}

	return err
}
