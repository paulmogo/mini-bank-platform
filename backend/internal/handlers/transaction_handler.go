package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"mini-bank-platform/internal/logger"
	"mini-bank-platform/internal/models"
	"mini-bank-platform/internal/services"
)

type TransactionHandler struct {
	transactionService *services.TransactionService
	auditService       *services.AuditService
}

func NewTransactionHandler(transactionService *services.TransactionService, auditService *services.AuditService) *TransactionHandler {
	return &TransactionHandler{
		transactionService: transactionService,
		auditService:       auditService,
	}
}

func (h *TransactionHandler) Transfer(c *gin.Context) {
	userID := c.GetString("user_id")

	var req models.TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: please check your input"})
		return
	}

	// Sanitize input
	req.Sanitize()

	transaction, err := h.transactionService.Transfer(userID, req)
	if err != nil {
		// Log failed transfer
		h.auditService.LogAudit(
			&userID,
			services.AuditTransferFailed,
			"transaction",
			nil,
			map[string]interface{}{
				"to_email": req.ToUserEmail,
				"currency": req.Currency,
				"amount":   req.Amount,
				"reason":   err.Error(),
			},
			c.ClientIP(),
			c.Request.UserAgent(),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Log successful transfer
	h.auditService.LogAudit(
		&userID,
		services.AuditTransfer,
		"transaction",
		&transaction.ID,
		map[string]interface{}{
			"to_email":       req.ToUserEmail,
			"currency":       req.Currency,
			"amount":         req.Amount,
			"transaction_id": transaction.ID,
		},
		c.ClientIP(),
		c.Request.UserAgent(),
	)

	c.JSON(http.StatusCreated, transaction)
}

func (h *TransactionHandler) Exchange(c *gin.Context) {
	userID := c.GetString("user_id")

	var req models.ExchangeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: please check your input"})
		return
	}

	// Sanitize input
	req.Sanitize()

	transaction, err := h.transactionService.Exchange(userID, req)
	if err != nil {
		// Log failed exchange
		h.auditService.LogAudit(
			&userID,
			services.AuditExchangeFailed,
			"transaction",
			nil,
			map[string]interface{}{
				"from_currency": req.FromCurrency,
				"to_currency":   req.ToCurrency,
				"amount":        req.Amount,
				"reason":        err.Error(),
			},
			c.ClientIP(),
			c.Request.UserAgent(),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Log successful exchange
	h.auditService.LogAudit(
		&userID,
		services.AuditExchange,
		"transaction",
		&transaction.ID,
		map[string]interface{}{
			"from_currency":  req.FromCurrency,
			"to_currency":    req.ToCurrency,
			"amount":         req.Amount,
			"transaction_id": transaction.ID,
		},
		c.ClientIP(),
		c.Request.UserAgent(),
	)

	c.JSON(http.StatusCreated, transaction)
}

func (h *TransactionHandler) GetTransactions(c *gin.Context) {
	userID := c.GetString("user_id")
	txType := c.Query("type")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	resp, err := h.transactionService.GetTransactions(userID, txType, page, limit)
	if err != nil {
		logger.Error("Failed to fetch transactions", map[string]interface{}{
			"user_id": userID,
			"error":   err.Error(),
		})
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch transactions"})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *TransactionHandler) GetTransactionReceipt(c *gin.Context) {
	userID := c.GetString("user_id")
	txID := c.Param("id")

	receipt, err := h.transactionService.GetTransactionReceipt(userID, txID)
	if err != nil {
		logger.Warn("Transaction receipt not found", map[string]interface{}{
			"user_id":        userID,
			"transaction_id": txID,
		})
		c.JSON(http.StatusNotFound, gin.H{"error": "Transaction not found"})
		return
	}

	c.JSON(http.StatusOK, receipt)
}

func (h *TransactionHandler) GetExchangeRate(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"USD_to_EUR": services.ExchangeRateUSDToEUR,
		"EUR_to_USD": 1 / services.ExchangeRateUSDToEUR,
	})
}
