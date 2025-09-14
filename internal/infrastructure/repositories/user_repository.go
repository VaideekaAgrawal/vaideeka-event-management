package repositories
import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"evently/internal/domain"
	"evently/internal/infrastructure"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/sirupsen/logrus"
)
type userRepository struct {
	db     *infrastructure.Database
	logger *logrus.Logger
}
func NewUserRepository(db *infrastructure.Database, logger *logrus.Logger) domain.UserRepository {
	return &userRepository{
		db:     db,
		logger: logger,
	}
}
const (
	createUserQuery = `
		INSERT INTO users (id, email, name, phone, metadata, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)`
	getUserByIDQuery = `
		SELECT id, email, name, phone, metadata, created_at
		FROM users
		WHERE id = $1`
	getUserByEmailQuery = `
		SELECT id, email, name, phone, metadata, created_at
		FROM users
		WHERE email = $1`
	updateUserQuery = `
		UPDATE users
		SET email = $2, name = $3, phone = $4, metadata = $5
		WHERE id = $1`
	deleteUserQuery = `
		DELETE FROM users
		WHERE id = $1`
	listUsersQuery = `
		SELECT id, email, name, phone, metadata, created_at
		FROM users
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2`
	countUsersQuery = `
		SELECT COUNT(*)
		FROM users`
)
func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
	user.ID = uuid.New()
	user.CreatedAt = time.Now()
	_, err := r.db.GetPool().Exec(ctx, createUserQuery,
		user.ID, user.Email, user.Name, user.Phone, user.Metadata, user.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	r.logger.WithFields(logrus.Fields{
		"user_id": user.ID,
		"email":   user.Email,
	}).Info("User created successfully")
	return nil
}
func (r *userRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	var user domain.User
	var metadataBytes []byte
	err := r.db.GetPool().QueryRow(ctx, getUserByIDQuery, id).Scan(
		&user.ID, &user.Email, &user.Name, &user.Phone, &metadataBytes, &user.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get user by ID: %w", err)
	}
	if len(metadataBytes) > 0 {
		if err := json.Unmarshal(metadataBytes, &user.Metadata); err != nil {
			r.logger.WithError(err).Warn("Failed to unmarshal user metadata")
			user.Metadata = make(map[string]any)
		}
	}
	return &user, nil
}
func (r *userRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	var metadataBytes []byte
	err := r.db.GetPool().QueryRow(ctx, getUserByEmailQuery, email).Scan(
		&user.ID, &user.Email, &user.Name, &user.Phone, &metadataBytes, &user.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}
	if len(metadataBytes) > 0 {
		if err := json.Unmarshal(metadataBytes, &user.Metadata); err != nil {
			r.logger.WithError(err).Warn("Failed to unmarshal user metadata")
			user.Metadata = make(map[string]any)
		}
	}
	return &user, nil
}
func (r *userRepository) Update(ctx context.Context, user *domain.User) error {
	_, err := r.db.GetPool().Exec(ctx, updateUserQuery,
		user.ID, user.Email, user.Name, user.Phone, user.Metadata)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	r.logger.WithFields(logrus.Fields{
		"user_id": user.ID,
		"email":   user.Email,
	}).Info("User updated successfully")
	return nil
}
func (r *userRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.db.GetPool().Exec(ctx, deleteUserQuery, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	r.logger.WithField("user_id", id).Info("User deleted successfully")
	return nil
}
func (r *userRepository) List(ctx context.Context, req domain.PaginationRequest) (*domain.PaginatedResponse[domain.User], error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}
	offset := infrastructure.GetOffset(req.Page, req.PageSize)
	var total int64
	err := r.db.GetPool().QueryRow(ctx, countUsersQuery).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count users: %w", err)
	}
	rows, err := r.db.GetPool().Query(ctx, listUsersQuery, req.PageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()
	var users []domain.User
	for rows.Next() {
		var user domain.User
		var metadataBytes []byte
		err := rows.Scan(
			&user.ID, &user.Email, &user.Name, &user.Phone, &metadataBytes, &user.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		if len(metadataBytes) > 0 {
			if err := json.Unmarshal(metadataBytes, &user.Metadata); err != nil {
				r.logger.WithError(err).Warn("Failed to unmarshal user metadata")
				user.Metadata = make(map[string]any)
			}
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate users: %w", err)
	}
	return &domain.PaginatedResponse[domain.User]{
		Data:       users,
		Page:       req.Page,
		PageSize:   req.PageSize,
		Total:      total,
		TotalPages: infrastructure.GetTotalPages(total, req.PageSize),
	}, nil
}
