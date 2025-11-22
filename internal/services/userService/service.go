package userService

import (
	"effective-mobile-task/internal/entities"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type UserService interface {
	CreateUser(user entities.UserRequest) (entities.UserResponse, error)
	ReadAllUsers() ([]entities.UserResponse, error)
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

	err := s.repo.CreateUser(user)
	if err != nil {
		s.logger.Error("Failed to create user", zap.Error(err), zap.Any("user", user))
		return entities.UserResponse{}, err
	}

	response := entities.UserResponse{
		Id:       user.Id,
		Login:    user.Login,
		Password: user.Password,
	}

	s.logger.Info("User created successfully", zap.Any("response", response))
	return response, nil
}

func (s userService) ReadAllUsers() ([]entities.UserResponse, error) {
	s.logger.Info("Reading all users")

	users, err := s.repo.ReadAllUsers()
	if err != nil {
		s.logger.Error("Failed to read all users", zap.Error(err))
		return []entities.UserResponse{}, err
	}

	response := make([]entities.UserResponse, 0, len(users))
	for _, user := range users {
		res := entities.UserResponse{
			Id:       user.Id,
			Login:    user.Login,
			Password: user.Password,
		}
		response = append(response, res)
	}

	s.logger.Info("All users read successfully", zap.Int("count", len(response)))
	return response, nil
}

func (s userService) ReadUserById(id string) (entities.UserResponse, error) {
	s.logger.Info("Reading user by id", zap.String("id", id))

	user, err := s.repo.ReadUserById(id)
	if err != nil {
		s.logger.Error("Failed to read user by id", zap.String("id", id), zap.Error(err))
		return entities.UserResponse{}, err
	}

	response := entities.UserResponse{
		Id:       user.Id,
		Login:    user.Login,
		Password: user.Password,
	}

	s.logger.Info("User read successfully", zap.Any("response", response))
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

	s.logger.Info("User updated successfully", zap.Any("response", response))
	return response, nil
}

func (s userService) DeleteUser(id string) error {
	s.logger.Info("Deleting user", zap.String("id", id))

	err := s.repo.DeleteUser(id)
	if err != nil {
		s.logger.Error("Failed to delete user", zap.String("id", id), zap.Error(err))
		return err
	}

	s.logger.Info("User deleted successfully", zap.String("id", id))
	return nil
}
