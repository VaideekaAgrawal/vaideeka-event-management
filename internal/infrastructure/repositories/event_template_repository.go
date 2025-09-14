package repositories

import (
	"context"
	"fmt"
	"evently/internal/domain"
	"evently/internal/infrastructure"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/sirupsen/logrus"
)

type eventTemplateRepository struct {
	db     *infrastructure.Database
	logger *logrus.Logger
}

func NewEventTemplateRepository(db *infrastructure.Database, logger *logrus.Logger) domain.EventTemplateRepository {
	return &eventTemplateRepository{
		db:     db,
		logger: logger,
	}
}

const (
	createEventTemplateQuery = `
		INSERT INTO event_templates (id, name, description, category, default_data, created_by, is_public, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	getEventTemplateByIDQuery = `
		SELECT id, name, description, category, default_data, created_by, is_public, created_at, updated_at
		FROM event_templates
		WHERE id = $1`

	listEventTemplatesQuery = `
		SELECT id, name, description, category, default_data, created_by, is_public, created_at, updated_at
		FROM event_templates
		WHERE ($1 = '' OR category = $1)
		AND ($2 = false OR is_public = $2)
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4`

	countEventTemplatesQuery = `
		SELECT COUNT(*)
		FROM event_templates
		WHERE ($1 = '' OR category = $1)
		AND ($2 = false OR is_public = $2)`

	updateEventTemplateQuery = `
		UPDATE event_templates 
		SET name = $2, description = $3, category = $4, default_data = $5, is_public = $6, updated_at = $7
		WHERE id = $1`

	deleteEventTemplateQuery = `
		DELETE FROM event_templates WHERE id = $1`
)

func (r *eventTemplateRepository) Create(ctx context.Context, template *domain.EventTemplate) error {
	_, err := r.db.GetPool().Exec(ctx, createEventTemplateQuery,
		template.ID, template.Name, template.Description, template.Category,
		template.DefaultData, template.CreatedBy, template.IsPublic, template.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create event template: %w", err)
	}

	r.logger.WithFields(logrus.Fields{
		"template_id": template.ID,
		"name":        template.Name,
		"category":    template.Category,
		"created_by":  template.CreatedBy,
		"is_public":   template.IsPublic,
	}).Info("Event template created successfully")
	return nil
}

func (r *eventTemplateRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.EventTemplate, error) {
	var template domain.EventTemplate
	var updatedAt infrastructure.NullableTime

	err := r.db.GetPool().QueryRow(ctx, getEventTemplateByIDQuery, id).Scan(
		&template.ID, &template.Name, &template.Description, &template.Category,
		&template.DefaultData, &template.CreatedBy, &template.IsPublic,
		&template.CreatedAt, &updatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get event template: %w", err)
	}

	if updatedAt.Valid {
		template.UpdatedAt = &updatedAt.Time
	}

	return &template, nil
}

func (r *eventTemplateRepository) List(ctx context.Context, pagination domain.PaginationRequest, category string, isPublic bool) (*domain.PaginatedResponse[domain.EventTemplate], error) {
	offset := infrastructure.GetOffset(pagination.Page, pagination.PageSize)

	rows, err := r.db.GetPool().Query(ctx, listEventTemplatesQuery, category, isPublic, pagination.PageSize, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list event templates: %w", err)
	}
	defer rows.Close()

	var templates []domain.EventTemplate
	for rows.Next() {
		var template domain.EventTemplate
		var updatedAt infrastructure.NullableTime

		err := rows.Scan(
			&template.ID, &template.Name, &template.Description, &template.Category,
			&template.DefaultData, &template.CreatedBy, &template.IsPublic,
			&template.CreatedAt, &updatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event template: %w", err)
		}

		if updatedAt.Valid {
			template.UpdatedAt = &updatedAt.Time
		}

		templates = append(templates, template)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate event templates: %w", err)
	}

	var total int64
	err = r.db.GetPool().QueryRow(ctx, countEventTemplatesQuery, category, isPublic).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count event templates: %w", err)
	}

	totalPages := infrastructure.GetTotalPages(total, pagination.PageSize)

	return &domain.PaginatedResponse[domain.EventTemplate]{
		Data:       templates,
		Page:       pagination.Page,
		PageSize:   pagination.PageSize,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (r *eventTemplateRepository) Update(ctx context.Context, template *domain.EventTemplate) error {
	_, err := r.db.GetPool().Exec(ctx, updateEventTemplateQuery,
		template.ID, template.Name, template.Description, template.Category,
		template.DefaultData, template.IsPublic, template.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to update event template: %w", err)
	}

	r.logger.WithFields(logrus.Fields{
		"template_id": template.ID,
		"name":        template.Name,
		"category":    template.Category,
	}).Info("Event template updated successfully")
	return nil
}

func (r *eventTemplateRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.GetPool().Exec(ctx, deleteEventTemplateQuery, id)
	if err != nil {
		return fmt.Errorf("failed to delete event template: %w", err)
	}

	r.logger.WithField("template_id", id).Info("Event template deleted successfully")
	return nil
}