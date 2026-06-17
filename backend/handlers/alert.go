package handlers

import (
	"cm9-backend/database"
	"cm9-backend/models"
	"cm9-backend/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AlertHandler struct {
	alertEngine *services.AlertEngine
}

func NewAlertHandler(ae *services.AlertEngine) *AlertHandler {
	return &AlertHandler{alertEngine: ae}
}

func (h *AlertHandler) GetAlerts(c *gin.Context) {
	level := c.Query("level")
	isResolved := c.Query("isResolved")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))

	query := database.DB.Model(&models.Alert{})

	if level != "" {
		query = query.Where("level = ?", level)
	}
	if isResolved != "" {
		resolved := isResolved == "true" || isResolved == "1"
		query = query.Where("is_resolved = ?", resolved)
	}

	var total int64
	query.Count(&total)

	var alerts []models.Alert
	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&alerts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error(), "data": nil})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"message": "success",
		"data": gin.H{
			"list":     alerts,
			"total":    total,
			"page":     page,
			"pageSize": pageSize,
		},
	})
}

func (h *AlertHandler) ResolveAlert(c *gin.Context) {
	id := c.Param("id")
	if err := h.alertEngine.ResolveAlert(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "已标记为已解决", "data": nil})
}

func (h *AlertHandler) GetActiveAlerts(c *gin.Context) {
	alerts, err := h.alertEngine.GetActiveAlerts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success", "data": alerts})
}
