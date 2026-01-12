package services

import (
	"encoding/json"

	"github.com/jmoiron/sqlx"
	"mini-bank-platform/internal/logger"
)

type AuditService struct {
	db *sqlx.DB
}

func NewAuditService(db *sqlx.DB) *AuditService {
	return &AuditService{db: db}
}

// AuditAction represents an auditable action
type AuditAction string

const (
	AuditLogin          AuditAction = "USER_LOGIN"
	AuditLoginFailed    AuditAction = "USER_LOGIN_FAILED"
	AuditRegister       AuditAction = "USER_REGISTER"
	AuditLogout         AuditAction = "USER_LOGOUT"
	AuditTransfer       AuditAction = "TRANSFER"
	AuditTransferFailed AuditAction = "TRANSFER_FAILED"
	AuditExchange       AuditAction = "EXCHANGE"
	AuditExchangeFailed AuditAction = "EXCHANGE_FAILED"
	AuditReconcile      AuditAction = "RECONCILE_CHECK"
)

// LogAudit records an audit entry
func (s *AuditService) LogAudit(userID *string, action AuditAction, resourceType string, resourceID *string, details map[string]interface{}, ipAddress, userAgent string) error {
	detailsJSON, err := json.Marshal(details)
	if err != nil {
		logger.Error("Failed to marshal audit details", map[string]interface{}{
			"error": err.Error(),
		})
		detailsJSON = []byte("{}")
	}

	_, err = s.db.Exec(`
		INSERT INTO audit_logs (user_id, action, resource_type, resource_id, details, ip_address, user_agent)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, userID, string(action), resourceType, resourceID, detailsJSON, ipAddress, userAgent)

	if err != nil {
		logger.Error("Failed to create audit log", map[string]interface{}{
			"error":  err.Error(),
			"action": string(action),
		})
		return err
	}

	// Also log to structured logger
	logger.AuditLog(string(action), stringOrEmpty(userID), details)

	return nil
}

func stringOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
