package api

import (
	"net/http"

	"webhook-service/internal/db"
	"webhook-service/internal/middleware"
	"webhook-service/internal/models"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	db *db.DB
}

func NewUserHandler(database *db.DB) *UserHandler {
	return &UserHandler{db: database}
}

func (h *UserHandler) GetMe(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "unauthorized"})
		return
	}

	user, err := h.db.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "user not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (h *UserHandler) GetUsage(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "unauthorized"})
		return
	}

	user, err := h.db.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to fetch user"})
		return
	}

	currentCount, err := h.db.GetCurrentUsage(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to fetch usage"})
		return
	}

	limit := h.db.GetUsageLimit(user.SubscriptionTier)
	percentUsed := 0
	if limit > 0 {
		percentUsed = (currentCount * 100) / limit
	}

	c.JSON(http.StatusOK, models.UsageResponse{
		CurrentCount: currentCount,
		Limit:        limit,
		Tier:         user.SubscriptionTier,
		PercentUsed:  percentUsed,
	})
}
