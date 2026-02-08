package api

import (
	"io"
	"net/http"
	"strconv"

	"webhook-service/internal/db"
	"webhook-service/internal/middleware"
	"webhook-service/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type WebhookHandler struct {
	db *db.DB
}

func NewWebhookHandler(database *db.DB) *WebhookHandler {
	return &WebhookHandler{db: database}
}

// CaptureWebhook handles incoming webhook requests
func (h *WebhookHandler) CaptureWebhook(c *gin.Context) {
	hookID := c.Param("hook_id")

	// Get project by hook ID
	project, err := h.db.GetProjectByHookID(hookID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "webhook endpoint not found"})
		return
	}

	// Get user and check usage limits
	user, err := h.db.GetUserByID(project.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to verify user"})
		return
	}

	// Check usage limit
	currentUsage, err := h.db.GetCurrentUsage(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to check usage"})
		return
	}

	limit := h.db.GetUsageLimit(user.SubscriptionTier)
	if currentUsage >= limit {
		c.JSON(http.StatusTooManyRequests, models.ErrorResponse{
			Error: "Monthly webhook limit exceeded. Please upgrade your plan.",
		})
		return
	}

	// Read request body
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "failed to read request body"})
		return
	}

	bodyStr := string(bodyBytes)
	if bodyStr == "" {
		bodyStr = ""
	}

	// Extract headers
	headers := make(map[string]string)
	for key, values := range c.Request.Header {
		if len(values) > 0 {
			headers[key] = values[0]
		}
	}

	// Extract query params
	queryParams := make(map[string]string)
	for key, values := range c.Request.URL.Query() {
		if len(values) > 0 {
			queryParams[key] = values[0]
		}
	}

	contentType := c.ContentType()
	sourceIP := c.ClientIP()

	// Store webhook
	_, err = h.db.CreateWebhook(
		project.ID,
		c.Request.Method,
		headers,
		queryParams,
		&bodyStr,
		&contentType,
		&sourceIP,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to store webhook"})
		return
	}

	// Increment usage
	go h.db.IncrementUsage(user.ID)

	c.JSON(http.StatusOK, gin.H{"message": "Webhook received"})
}

func (h *WebhookHandler) ListWebhooks(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "unauthorized"})
		return
	}

	projectID, err := uuid.Parse(c.Param("project_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid project ID"})
		return
	}

	// Verify project ownership
	project, err := h.db.GetProjectByID(projectID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "project not found"})
		return
	}

	if project.UserID != userID {
		c.JSON(http.StatusForbidden, models.ErrorResponse{Error: "access denied"})
		return
	}

	// Parse pagination
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize

	webhooks, err := h.db.GetWebhooksByProjectID(projectID, pageSize, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to fetch webhooks"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"webhooks": webhooks,
		"page":     page,
		"pageSize": pageSize,
	})
}

func (h *WebhookHandler) GetWebhook(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "unauthorized"})
		return
	}

	webhookID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid webhook ID"})
		return
	}

	webhook, err := h.db.GetWebhookByID(webhookID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "webhook not found"})
		return
	}

	// Verify ownership via project
	project, err := h.db.GetProjectByID(webhook.ProjectID)
	if err != nil || project.UserID != userID {
		c.JSON(http.StatusForbidden, models.ErrorResponse{Error: "access denied"})
		return
	}

	c.JSON(http.StatusOK, webhook)
}

func (h *WebhookHandler) DeleteWebhook(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "unauthorized"})
		return
	}

	webhookID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid webhook ID"})
		return
	}

	// Verify ownership
	webhook, err := h.db.GetWebhookByID(webhookID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "webhook not found"})
		return
	}

	project, err := h.db.GetProjectByID(webhook.ProjectID)
	if err != nil || project.UserID != userID {
		c.JSON(http.StatusForbidden, models.ErrorResponse{Error: "access denied"})
		return
	}

	err = h.db.DeleteWebhook(webhookID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to delete webhook"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Webhook deleted successfully"})
}
