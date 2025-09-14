package repositories

import (
	"context"
	"fmt"
	"evently/internal/domain"
	"evently/internal/infrastructure"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type auditLogRepository struct {
	db     *infrastructure.Database
	logger *logrus.Logger
}

func NewAuditLogRepository(db *infrastructure.Database, logger *logrus.Logger) domain.AuditLogRepository {
	return &auditLogRepository{
		db:     db,
		logger: logger,
	}
}

const (
	createAuditLogQuery = `
		INSERT INTO audit_logs (id, user_id, action, resource_type, resource_id, old_values, new_values, ip_address, user_agent, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	listAuditLogsQuery = `
		SELECT id, user_id, action, resource_type, resource_id, old_values, new_values, ip_address, user_agent, created_at
		FROM audit_logs
		WHERE ($1 = '' OR resource_type = $1)
		AND ($2 IS NULL OR user_id = $2)
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4`

	countAuditLogsQuery = `
		SELECT COUNT(*)
		FROM audit_logs
		WHERE ($1 = '' OR resource_type = $1)
		AND ($2 IS NULL OR user_id = $2)`
)

func (r *auditLogRepository) Create(ctx context.Context, auditLog *domain.AuditLog) error {
	var userID infrastructure.NullableUUID
	if auditLog.UserID != nil {
		userID = infrastructure.NullableUUID{
			UUID:  auditLog.UserID.String(),
			Valid: true,
		}
	}

	var resourceID infrastructure.NullableUUID
	if auditLog.ResourceID != nil {
		resourceID = infrastructure.NullableUUID{
			UUID:  auditLog.ResourceID.String(),
			Valid: true,
		}
	}

	_, err := r.db.GetPool().Exec(ctx, createAuditLogQuery,
		auditLog.ID, userID, auditLog.Action, auditLog.ResourceType, resourceID,
		auditLog.OldValues, auditLog.NewValues, auditLog.IPAddress, auditLog.UserAgent, auditLog.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create audit log: %w", err)
	}

	r.logger.WithFields(logrus.Fields{
		"audit_id":      auditLog.ID,
		"user_id":       auditLog.UserID,
		"action":        auditLog.Action,
		"resource_type": auditLog.ResourceType,
		"resource_id":   auditLog.ResourceID,
	}).Info("Audit log created successfully")
	return nil
}

func (r *auditLogRepository) List(ctx context.Context, pagination domain.PaginationRequest, resourceType string, userID *uuid.UUID) ([]domain.AuditLog, int64, error) {
	offset := infrastructure.GetOffset(pagination.Page, pagination.PageSize)

	var userIDNullable infrastructure.NullableUUID
	if userID != nil {
		userIDNullable = infrastructure.NullableUUID{
			UUID:  userID.String(),
			Valid: true,
		}
	}

	rows, err := r.db.GetPool().Query(ctx, listAuditLogsQuery, resourceType, userIDNullable, pagination.PageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list audit logs: %w", err)
	}
	defer rows.Close()

	var auditLogs []domain.AuditLog
	for rows.Next() {
		var auditLog domain.AuditLog
		var userIDScan infrastructure.NullableUUID
		var resourceIDScan infrastructure.NullableUUID

		err := rows.Scan(
			&auditLog.ID, &userIDScan, &auditLog.Action, &auditLog.ResourceType,
			&resourceIDScan, &auditLog.OldValues, &auditLog.NewValues,
			&auditLog.IPAddress, &auditLog.UserAgent, &auditLog.CreatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan audit log: %w", err)
		}

		if userIDScan.Valid {
			if parsedUUID, err := uuid.Parse(userIDScan.UUID); err == nil {
				auditLog.UserID = &parsedUUID
			}
		}

		if resourceIDScan.Valid {
			if parsedUUID, err := uuid.Parse(resourceIDScan.UUID); err == nil {
				auditLog.ResourceID = &parsedUUID
			}
		}

		auditLogs = append(auditLogs, auditLog)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("failed to iterate audit logs: %w", err)
	}

	var total int64
	err = r.db.GetPool().QueryRow(ctx, countAuditLogsQuery, resourceType, userIDNullable).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count audit logs: %w", err)
	}

	return auditLogs, total, nil
}