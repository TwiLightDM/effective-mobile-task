package userService

import (
	"effective-mobile-task/internal/entities"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type UserService interface {
	CreateUser(user entities.UserRequest) (entities.UserResponse, error)
	ReadAllUsers(page, size int) ([]entities.UserResponse, error)
	ReadUserById(id string) (entities.UserResponse, error)
	UpdateUser(id string, user entities.UserRequest) (entities.UserResponse, error)
	DeleteUser(id string) error
}

type userService struct {
	repo   UserRepository
	logger *zap.Logger
}

func NewUserService(repo UserRepository, logger *zap.Logger) UserService {
	return &userService{
		repo:   repo,
		logger: logger,
	}
}

func (s userService) CreateUser(request entities.UserRequest) (entities.UserResponse, error) {
	s.logger.Info("Creating user", zap.Any("request", request))

	user := entities.User{
		Id:       uuid.NewString(),
		Login:    request.Login,
		Password: request.Password,
	}

	if err := s.repo.CreateUser(user); err != nil {
		s.logger.Error("Failed to create user", zap.Any("user", user), zap.Error(err))
		return entities.UserResponse{}, err
	}

	response := entities.UserResponse{
		Id:       user.Id,
		Login:    user.Login,
		Password: user.Password,
	}

	s.logger.Info("User created successfully", zap.String("id", response.Id), zap.String("login", response.Login))
	return response, nil
}

func (s userService) ReadAllUsers(page, size int) ([]entities.UserResponse, error) {
	s.logger.Info("Reading all users", zap.Int("page", page), zap.Int("size", size))
	offset := (page - 1) * size

	users, err := s.repo.ReadAllUsers(size, offset)
	if err != nil {
		s.logger.Error("Failed to read all users", zap.Error(err))
		return nil, err
	}

	response := make([]entities.UserResponse, 0, len(users))
	for _, user := range users {
		response = append(response, entities.UserResponse{
			Id:       user.Id,
			Login:    user.Login,
			Password: user.Password,
		})
	}

	s.logger.Info("All users read successfully", zap.Int("count", len(response)))
	return response, nil
}

func (s userService) ReadUserById(id string) (entities.UserResponse, error) {
	s.logger.Info("Reading user by ID", zap.String("id", id))

	user, err := s.repo.ReadUserById(id)
	if err != nil {
		s.logger.Error("Failed to read user by ID", zap.String("id", id), zap.Error(err))
		return entities.UserResponse{}, err
	}

	response := entities.UserResponse{
		Id:       user.Id,
		Login:    user.Login,
		Password: user.Password,
	}

	s.logger.Info("User read successfully", zap.String("id", response.Id), zap.String("login", response.Login))
	return response, nil
}

func (s userService) UpdateUser(id string, request entities.UserRequest) (entities.UserResponse, error) {
	s.logger.Info("Updating user", zap.String("id", id), zap.Any("request", request))

	user := entities.User{
		Login:    request.Login,
		Password: request.Password,
	}

	user, err := s.repo.UpdateUser(id, user)
	if err != nil {
		s.logger.Error("Failed to update user", zap.String("id", id), zap.Error(err))
		return entities.UserResponse{}, err
	}

	response := entities.UserResponse{
		Id:       user.Id,
		Login:    user.Login,
		Password: user.Password,
	}

	s.logger.Info("User updated successfully", zap.String("id", response.Id), zap.String("login", response.Login))
	return response, nil
}

func (s userService) DeleteUser(id string) error {
	s.logger.Info("Deleting user", zap.String("id", id))

	if err := s.repo.DeleteUser(id); err != nil {
		s.logger.Error("Failed to delete user", zap.String("id", id), zap.Error(err))
		return err
	}

	s.logger.Info("User deleted successfully", zap.String("id", id))
	return nil
}
