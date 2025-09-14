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

type exportJobRepository struct {
	db     *infrastructure.Database
	logger *logrus.Logger
}

func NewExportJobRepository(db *infrastructure.Database, logger *logrus.Logger) domain.ExportJobRepository {
	return &exportJobRepository{
		db:     db,
		logger: logger,
	}
}

const (
	createExportJobQuery = `
		INSERT INTO export_jobs (id, user_id, data_type, format, status, file_path, download_url, filters, file_size, expires_at, created_at, completed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`

	getExportJobByIDQuery = `
		SELECT id, user_id, data_type, format, status, file_path, download_url, filters, file_size, expires_at, created_at, completed_at
		FROM export_jobs
		WHERE id = $1`

	listExportJobsByUserQuery = `
		SELECT id, user_id, data_type, format, status, file_path, download_url, filters, file_size, expires_at, created_at, completed_at
		FROM export_jobs
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	countExportJobsByUserQuery = `
		SELECT COUNT(*)
		FROM export_jobs
		WHERE user_id = $1`

	updateExportJobQuery = `
		UPDATE export_jobs 
		SET status = $2, file_path = $3, download_url = $4, file_size = $5, completed_at = $6
		WHERE id = $1`

	deleteExportJobQuery = `
		DELETE FROM export_jobs WHERE id = $1`
)

func (r *exportJobRepository) Create(ctx context.Context, job *domain.ExportJob) error {
	_, err := r.db.GetPool().Exec(ctx, createExportJobQuery,
		job.ID, job.UserID, job.DataType, job.Format, job.Status,
		job.FilePath, job.DownloadURL, job.Filters, job.FileSize,
		job.ExpiresAt, job.CreatedAt, job.CompletedAt)
	if err != nil {
		return fmt.Errorf("failed to create export job: %w", err)
	}

	r.logger.WithFields(logrus.Fields{
		"export_job_id": job.ID,
		"user_id":       job.UserID,
		"data_type":     job.DataType,
		"format":        job.Format,
		"status":        job.Status,
	}).Info("Export job created successfully")
	return nil
}

func (r *exportJobRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.ExportJob, error) {
	var job domain.ExportJob
	var completedAt infrastructure.NullableTime

	err := r.db.GetPool().QueryRow(ctx, getExportJobByIDQuery, id).Scan(
		&job.ID, &job.UserID, &job.DataType, &job.Format, &job.Status,
		&job.FilePath, &job.DownloadURL, &job.Filters, &job.FileSize,
		&job.ExpiresAt, &job.CreatedAt, &completedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get export job: %w", err)
	}

	if completedAt.Valid {
		job.CompletedAt = &completedAt.Time
	}

	return &job, nil
}

func (r *exportJobRepository) ListByUserID(ctx context.Context, userID uuid.UUID, pagination domain.PaginationRequest) ([]domain.ExportJob, int64, error) {
	offset := infrastructure.GetOffset(pagination.Page, pagination.PageSize)

	rows, err := r.db.GetPool().Query(ctx, listExportJobsByUserQuery, userID, pagination.PageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list export jobs: %w", err)
	}
	defer rows.Close()

	var jobs []domain.ExportJob
	for rows.Next() {
		var job domain.ExportJob
		var completedAt infrastructure.NullableTime

		err := rows.Scan(
			&job.ID, &job.UserID, &job.DataType, &job.Format, &job.Status,
			&job.FilePath, &job.DownloadURL, &job.Filters, &job.FileSize,
			&job.ExpiresAt, &job.CreatedAt, &completedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan export job: %w", err)
		}

		if completedAt.Valid {
			job.CompletedAt = &completedAt.Time
		}

		jobs = append(jobs, job)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("failed to iterate export jobs: %w", err)
	}

	var total int64
	err = r.db.GetPool().QueryRow(ctx, countExportJobsByUserQuery, userID).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count export jobs: %w", err)
	}

	return jobs, total, nil
}

func (r *exportJobRepository) Update(ctx context.Context, job *domain.ExportJob) error {
	_, err := r.db.GetPool().Exec(ctx, updateExportJobQuery,
		job.ID, job.Status, job.FilePath, job.DownloadURL, job.FileSize, job.CompletedAt)
	if err != nil {
		return fmt.Errorf("failed to update export job: %w", err)
	}

	r.logger.WithFields(logrus.Fields{
		"export_job_id": job.ID,
		"status":        job.Status,
		"file_path":     job.FilePath,
		"file_size":     job.FileSize,
	}).Info("Export job updated successfully")
	return nil
}

func (r *exportJobRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.GetPool().Exec(ctx, deleteExportJobQuery, id)
	if err != nil {
		return fmt.Errorf("failed to delete export job: %w", err)
	}

	r.logger.WithField("export_job_id", id).Info("Export job deleted successfully")
	return nil
}