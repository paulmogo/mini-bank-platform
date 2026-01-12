package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"mini-bank-platform/internal/logger"
	"mini-bank-platform/internal/services"
)

type AccountHandler struct {
	accountService *services.AccountService
}

func NewAccountHandler(accountService *services.AccountService) *AccountHandler {
	return &AccountHandler{accountService: accountService}
}

func (h *AccountHandler) GetAccounts(c *gin.Context) {
	userID := c.GetString("user_id")
	accounts, err := h.accountService.GetUserAccounts(userID)
	if err != nil {
		logger.Error("Failed to fetch accounts", map[string]interface{}{
			"user_id": userID,
			"error":   err.Error(),
		})
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch accounts"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"accounts": accounts})
}

func (h *AccountHandler) GetAccountBalance(c *gin.Context) {
	userID := c.GetString("user_id")
	accountID := c.Param("id")

	account, err := h.accountService.GetAccountBalance(accountID, userID)
	if err != nil {
		logger.Warn("Account not found", map[string]interface{}{
			"user_id":    userID,
			"account_id": accountID,
		})
		c.JSON(http.StatusNotFound, gin.H{"error": "Account not found"})
		return
	}

	c.JSON(http.StatusOK, account)
}

// ReconcileBalances is admin-only and checks ledger consistency
func (h *AccountHandler) ReconcileBalances(c *gin.Context) {
	userID := c.GetString("user_id")

	// Log the reconciliation check
	logger.AuditLog("RECONCILE_CHECK", userID, map[string]interface{}{
		"ip_address": c.ClientIP(),
	})

	discrepancies, err := h.accountService.ReconcileBalances()
	if err != nil {
		logger.Error("Failed to reconcile balances", map[string]interface{}{
			"user_id": userID,
			"error":   err.Error(),
		})
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to reconcile balances"})
		return
	}

	if len(discrepancies) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "All account balances are consistent with ledger entries",
		})
		return
	}

	logger.Warn("Balance discrepancies found", map[string]interface{}{
		"count": len(discrepancies),
	})

	c.JSON(http.StatusOK, gin.H{
		"status":        "discrepancies_found",
		"discrepancies": discrepancies,
	})
}
