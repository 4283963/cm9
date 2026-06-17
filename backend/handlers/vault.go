package handlers

import (
	"cm9-backend/database"
	"cm9-backend/models"
	"cm9-backend/services"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const vaultMaxRetries = 10

type VaultHandler struct {
	stateMachine  *services.StateMachine
	allocationSvc *services.AllocationService
}

func NewVaultHandler(sm *services.StateMachine, as *services.AllocationService) *VaultHandler {
	return &VaultHandler{
		stateMachine:  sm,
		allocationSvc: as,
	}
}

func retryVaultTx(fn func(tx *gorm.DB) error) error {
	var lastErr error
	for i := 0; i < vaultMaxRetries; i++ {
		err := database.DB.Transaction(fn)
		if err == nil {
			return nil
		}
		if errors.Is(err, services.ErrOptimisticLockConflict) {
			lastErr = err
			time.Sleep(time.Duration(i+1) * 50 * time.Millisecond)
			continue
		}
		return err
	}
	return fmt.Errorf("重试%d次后仍失败: %w", vaultMaxRetries, lastErr)
}

func (h *VaultHandler) ReportSensorData(c *gin.Context) {
	var req struct {
		SensorID     string  `json:"sensorId" binding:"required"`
		CashWeight   float64 `json:"cashWeight"`
		TailBoxCount int     `json:"tailBoxCount"`
		RecordedAt   string  `json:"recordedAt"`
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

	txErr := retryVaultTx(func(tx *gorm.DB) error {
		if err := tx.Create(sensorData).Error; err != nil {
			return err
		}

		if req.CashWeight <= 0 && req.TailBoxCount <= 0 {
			return nil
		}

		var vaultStatus models.VaultStatus
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Order("created_at DESC").First(&vaultStatus).Error; err != nil {
			return err
		}

		beforeCash := vaultStatus.CurrentCashWeight
		beforeTailBox := vaultStatus.CurrentTailBoxCount
		versionBefore := vaultStatus.Version

		if req.CashWeight > 0 {
			vaultStatus.CurrentCashWeight = req.CashWeight
		}
		if req.TailBoxCount > 0 {
			vaultStatus.CurrentTailBoxCount = req.TailBoxCount
		}
		vaultStatus.UpdatedAt = time.Now()
		vaultStatus.Version++

		var pendingAllocs []models.Allocation
		tx.Where("status IN ?", []string{"待审批", "已审批", "在途"}).Find(&pendingAllocs)
		newState := h.stateMachine.EvaluateState(&vaultStatus, pendingAllocs)
		vaultStatus.State = newState

		result := tx.Model(&models.VaultStatus{}).
			Where("id = ? AND version = ?", vaultStatus.ID, versionBefore).
			Updates(map[string]interface{}{
				"current_cash_weight":    vaultStatus.CurrentCashWeight,
				"current_tail_box_count": vaultStatus.CurrentTailBoxCount,
				"state":                  vaultStatus.State,
				"version":                vaultStatus.Version,
				"updated_at":             vaultStatus.UpdatedAt,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return services.ErrOptimisticLockConflict
		}

		deltaCash := vaultStatus.CurrentCashWeight - beforeCash
		deltaTailBox := vaultStatus.CurrentTailBoxCount - beforeTailBox

		balanceLog := &models.VaultBalanceLog{
			ID:                 uuid.New(),
			ChangeType:         "传感器同步",
			BeforeCashWeight:   beforeCash,
			AfterCashWeight:    vaultStatus.CurrentCashWeight,
			DeltaCashWeight:    deltaCash,
			BeforeTailBoxCount: beforeTailBox,
			AfterTailBoxCount:  vaultStatus.CurrentTailBoxCount,
			DeltaTailBoxCount:  deltaTailBox,
			VaultVersionBefore: versionBefore,
			VaultVersionAfter:  vaultStatus.Version,
			CreatedAt:          time.Now(),
		}
		if err := tx.Create(balanceLog).Error; err != nil {
			return err
		}

		return nil
	})

	if txErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": txErr.Error(), "data": nil})
		return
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
		"code":    0,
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
			"version":                vaultStatus.Version,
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

	txErr := retryVaultTx(func(tx *gorm.DB) error {
		var vaultStatus models.VaultStatus
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Order("created_at DESC").First(&vaultStatus).Error; err != nil {
			vaultStatus = models.VaultStatus{
				TotalCapacity:          req.TotalCapacity,
				CurrentCashWeight:      0,
				CurrentTailBoxCount:    0,
				SafetyStockWeight:      req.SafetyStockWeight,
				SafetyTailBoxCount:     req.SafetyTailBoxCount,
				WarningThresholdRatio:  req.WarningThresholdRatio,
				CriticalThresholdRatio: req.CriticalThresholdRatio,
				State:                  "正常",
				Version:                0,
				CreatedAt:              time.Now(),
				UpdatedAt:              time.Now(),
			}
			return tx.Create(&vaultStatus).Error
		}

		versionBefore := vaultStatus.Version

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
		vaultStatus.Version++

		var pendingAllocs []models.Allocation
		tx.Where("status IN ?", []string{"待审批", "已审批", "在途"}).Find(&pendingAllocs)
		newState := h.stateMachine.EvaluateState(&vaultStatus, pendingAllocs)
		vaultStatus.State = newState

		result := tx.Model(&models.VaultStatus{}).
			Where("id = ? AND version = ?", vaultStatus.ID, versionBefore).
			Updates(map[string]interface{}{
				"total_capacity":           vaultStatus.TotalCapacity,
				"safety_stock_weight":      vaultStatus.SafetyStockWeight,
				"safety_tail_box_count":    vaultStatus.SafetyTailBoxCount,
				"warning_threshold_ratio":  vaultStatus.WarningThresholdRatio,
				"critical_threshold_ratio": vaultStatus.CriticalThresholdRatio,
				"state":                    vaultStatus.State,
				"version":                  vaultStatus.Version,
				"updated_at":               vaultStatus.UpdatedAt,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return services.ErrOptimisticLockConflict
		}

		return nil
	})

	if txErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": txErr.Error(), "data": nil})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "更新成功", "data": nil})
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
