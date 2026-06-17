package handlers

import (
	"cm9-backend/database"
	"cm9-backend/models"
	"cm9-backend/services"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type VaultHandler struct {
	stateMachine *services.StateMachine
	allocationSvc *services.AllocationService
}

func NewVaultHandler(sm *services.StateMachine, as *services.AllocationService) *VaultHandler {
	return &VaultHandler{
		stateMachine: sm,
		allocationSvc: as,
	}
}

func (h *VaultHandler) ReportSensorData(c *gin.Context) {
	var req struct {
		SensorID     string    `json:"sensorId" binding:"required"`
		CashWeight   float64   `json:"cashWeight"`
		TailBoxCount int       `json:"tailBoxCount"`
		RecordedAt   string    `json:"recordedAt"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error(), "data": nil})
		return
	}

	recordedAt := time.Now()
	if req.RecordedAt != "" {
		if t, err := time.Parse(time.RFC3339, req.RecordedAt); err == nil {
			recordedAt = t
		}
	}

	sensorData := &models.VaultSensorData{
		SensorID:     req.SensorID,
		CashWeight:   req.CashWeight,
		TailBoxCount: req.TailBoxCount,
		RecordedAt:   recordedAt,
		CreatedAt:    time.Now(),
	}

	if err := database.DB.Create(sensorData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error(), "data": nil})
		return
	}

	var vaultStatus models.VaultStatus
	if err := database.DB.Order("created_at DESC").First(&vaultStatus).Error; err == nil {
		if req.CashWeight > 0 {
			vaultStatus.CurrentCashWeight = req.CashWeight
		}
		if req.TailBoxCount > 0 {
			vaultStatus.CurrentTailBoxCount = req.TailBoxCount
		}
		vaultStatus.UpdatedAt = time.Now()

		pendingAllocs, _ := h.allocationSvc.GetPendingAllocations()
		newState := h.stateMachine.EvaluateState(&vaultStatus, pendingAllocs)
		vaultStatus.State = newState

		database.DB.Save(&vaultStatus)
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "传感器数据上报成功", "data": sensorData})
}

func (h *VaultHandler) GetVaultStatus(c *gin.Context) {
	var vaultStatus models.VaultStatus
	if err := database.DB.Order("created_at DESC").First(&vaultStatus).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "金库状态不存在", "data": nil})
		return
	}

	pendingAllocs, _ := h.allocationSvc.GetPendingAllocations()
	projectedCash, projectedUsage := h.stateMachine.CalculateProjectedCapacity(&vaultStatus, pendingAllocs)
	availableCapacity := h.stateMachine.GetAvailableCapacity(&vaultStatus, pendingAllocs)
	safetyBuffer := h.stateMachine.GetSafetyBuffer(&vaultStatus, pendingAllocs)

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"message": "success",
		"data": gin.H{
			"id":                     vaultStatus.ID,
			"totalCapacity":          vaultStatus.TotalCapacity,
			"currentCashWeight":      vaultStatus.CurrentCashWeight,
			"currentTailBoxCount":    vaultStatus.CurrentTailBoxCount,
			"safetyStockWeight":      vaultStatus.SafetyStockWeight,
			"safetyTailBoxCount":     vaultStatus.SafetyTailBoxCount,
			"warningThresholdRatio":  vaultStatus.WarningThresholdRatio,
			"criticalThresholdRatio": vaultStatus.CriticalThresholdRatio,
			"state":                  vaultStatus.State,
			"percentage":             vaultStatus.UsagePercentage(),
			"projectedCashWeight":    projectedCash,
			"projectedPercentage":    projectedUsage,
			"availableCapacity":      availableCapacity,
			"safetyBuffer":           safetyBuffer,
			"pendingAllocationCount": len(pendingAllocs),
			"currentAmount":          vaultStatus.CurrentCashWeight / 10000,
			"totalAmount":            vaultStatus.TotalCapacity / 10000,
			"updatedAt":              vaultStatus.UpdatedAt,
		},
	})
}

func (h *VaultHandler) UpdateVaultStatus(c *gin.Context) {
	var req struct {
		TotalCapacity          float64 `json:"totalCapacity"`
		SafetyStockWeight      float64 `json:"safetyStockWeight"`
		SafetyTailBoxCount     int     `json:"safetyTailBoxCount"`
		WarningThresholdRatio  float64 `json:"warningThresholdRatio"`
		CriticalThresholdRatio float64 `json:"criticalThresholdRatio"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error(), "data": nil})
		return
	}

	var vaultStatus models.VaultStatus
	if err := database.DB.Order("created_at DESC").First(&vaultStatus).Error; err != nil {
		vaultStatus = models.VaultStatus{
			TotalCapacity:         req.TotalCapacity,
			CurrentCashWeight:     0,
			CurrentTailBoxCount:   0,
			SafetyStockWeight:     req.SafetyStockWeight,
			SafetyTailBoxCount:    req.SafetyTailBoxCount,
			WarningThresholdRatio: req.WarningThresholdRatio,
			CriticalThresholdRatio: req.CriticalThresholdRatio,
			State:                 "正常",
			CreatedAt:             time.Now(),
			UpdatedAt:             time.Now(),
		}
		if err := database.DB.Create(&vaultStatus).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error(), "data": nil})
			return
		}
	} else {
		if req.TotalCapacity > 0 {
			vaultStatus.TotalCapacity = req.TotalCapacity
		}
		if req.SafetyStockWeight > 0 {
			vaultStatus.SafetyStockWeight = req.SafetyStockWeight
		}
		if req.SafetyTailBoxCount > 0 {
			vaultStatus.SafetyTailBoxCount = req.SafetyTailBoxCount
		}
		if req.WarningThresholdRatio > 0 {
			vaultStatus.WarningThresholdRatio = req.WarningThresholdRatio
		}
		if req.CriticalThresholdRatio > 0 {
			vaultStatus.CriticalThresholdRatio = req.CriticalThresholdRatio
		}
		vaultStatus.UpdatedAt = time.Now()

		pendingAllocs, _ := h.allocationSvc.GetPendingAllocations()
		newState := h.stateMachine.EvaluateState(&vaultStatus, pendingAllocs)
		vaultStatus.State = newState

		if err := database.DB.Save(&vaultStatus).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error(), "data": nil})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "更新成功", "data": vaultStatus})
}

func (h *VaultHandler) GetSensorHistory(c *gin.Context) {
	limit := 50
	var sensorData []models.VaultSensorData
	if err := database.DB.Order("recorded_at DESC").Limit(limit).Find(&sensorData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success", "data": sensorData})
}
