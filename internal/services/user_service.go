package services
import (
	"context"
	"fmt"
	"evently/internal/domain"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)
type UserService struct {
	userRepo domain.UserRepository
	logger   *logrus.Logger
}
func NewUserService(userRepo domain.UserRepository, logger *logrus.Logger) *UserService {
	return &UserService{
		userRepo: userRepo,
		logger:   logger,
	}
}
func (s *UserService) CreateUser(ctx context.Context, user *domain.User) error {
	if err := s.validateUser(user); err != nil {
		return err
	}
	_, err := s.userRepo.GetByEmail(ctx, user.Email)
	if err == nil {
		return fmt.Errorf("user with email %s already exists", user.Email)
	}
	if err != domain.ErrNotFound {
		return fmt.Errorf("failed to check for existing user: %w", err)
	}
	if err := s.userRepo.Create(ctx, user); err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	s.logger.WithFields(logrus.Fields{
		"user_id": user.ID,
		"email":   user.Email,
		"name":    user.Name,
	}).Info("User created successfully")
	return nil
}
func (s *UserService) validateUser(user *domain.User) error {
	if user.Email == "" {
		return fmt.Errorf("email is required")
	}
	if user.Name == "" {
		return fmt.Errorf("name is required")
	}
	if !isValidEmail(user.Email) {
		return fmt.Errorf("invalid email format")
	}
	return nil
}
func isValidEmail(email string) bool {
	if len(email) < 5 {
		return false
	}
	hasAt := false
	hasDot := false
	for i, char := range email {
		if char == '@' {
			if hasAt || i == 0 || i == len(email)-1 {
				return false
			}
			hasAt = true
		}
		if char == '.' && hasAt && i > 0 && i < len(email)-1 {
			hasDot = true
		}
	}
	return hasAt && hasDot
}
func (s *UserService) GetUser(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	return s.userRepo.GetByID(ctx, userID)
}
func (s *UserService) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	return s.userRepo.GetByEmail(ctx, email)
}
func (s *UserService) UpdateUser(ctx context.Context, user *domain.User) error {
	if err := s.validateUser(user); err != nil {
		return err
	}
	existingUser, err := s.userRepo.GetByID(ctx, user.ID)
	if err != nil {
		return fmt.Errorf("failed to get existing user: %w", err)
	}
	if existingUser.Email != user.Email {
		_, err := s.userRepo.GetByEmail(ctx, user.Email)
		if err == nil {
			return fmt.Errorf("user with email %s already exists", user.Email)
		}
		if err != domain.ErrNotFound {
			return fmt.Errorf("failed to check for existing user with new email: %w", err)
		}
	}
	if err := s.userRepo.Update(ctx, user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	s.logger.WithFields(logrus.Fields{
		"user_id": user.ID,
		"email":   user.Email,
		"name":    user.Name,
	}).Info("User updated successfully")
	return nil
}
func (s *UserService) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	_, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user: %w", err)
	}
	if err := s.userRepo.Delete(ctx, userID); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	s.logger.WithField("user_id", userID).Info("User deleted successfully")
	return nil
}
func (s *UserService) ListUsers(ctx context.Context, req domain.PaginationRequest) (*domain.PaginatedResponse[domain.User], error) {
	return s.userRepo.List(ctx, req)
}
