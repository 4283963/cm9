package services

import (
	"cm9-backend/database"
	"cm9-backend/models"
	"fmt"
	"log"
	"sync"
	"time"

	"gorm.io/gorm"
)

type AlertEngine struct {
	stateMachine *StateMachine
	wsHub        interface {
		Broadcast(message interface{})
	}
	lastState string
	mu        sync.RWMutex
}

func NewAlertEngine(sm *StateMachine, wsHub interface{ Broadcast(message interface{}) }) *AlertEngine {
	return &AlertEngine{
		stateMachine: sm,
		wsHub:        wsHub,
		lastState:    "正常",
	}
}

func (ae *AlertEngine) EvaluateAndAlertInTx(tx *gorm.DB, vaultStatus *models.VaultStatus, allocations []models.Allocation) error {
	ae.mu.Lock()
	defer ae.mu.Unlock()

	newState := ae.stateMachine.EvaluateState(vaultStatus, allocations)

	if newState != ae.lastState {
		ae.lastState = newState

		if newState != "正常" {
			alert := &models.Alert{
				Level:         newState,
				Title:         ae.getAlertTitle(newState),
				Message:       ae.getAlertMessage(newState, vaultStatus, allocations),
				VaultStatusID: &vaultStatus.ID,
				IsRead:        false,
				IsResolved:    false,
				CreatedAt:     time.Now(),
			}

			if err := tx.Create(alert).Error; err != nil {
				log.Printf("Failed to create alert: %v", err)
				return err
			}

			ae.wsHub.Broadcast(map[string]interface{}{
				"type":     "alert",
				"id":       alert.ID.String(),
				"level":    alert.Level,
				"title":    alert.Title,
				"message":  alert.Message,
				"time":     alert.CreatedAt.Format("2006-01-02 15:04:05"),
				"resolved": alert.IsResolved,
				"data": map[string]interface{}{
					"vaultState":      newState,
					"currentCash":     vaultStatus.CurrentCashWeight,
					"safetyStock":     vaultStatus.SafetyStockWeight,
					"pendingAllocs":   len(allocations),
					"usagePercentage": vaultStatus.UsagePercentage(),
				},
			})

			log.Printf("ALERT TRIGGERED: [%s] %s", newState, alert.Title)
		}
	}

	return nil
}

func (ae *AlertEngine) CheckAndAlertAllocationInTx(tx *gorm.DB, vaultStatus *models.VaultStatus, alloc *models.Allocation, pendingAllocations []models.Allocation) error {
	collision, level, message := ae.stateMachine.CheckCollision(vaultStatus, alloc)

	if collision {
		alert := &models.Alert{
			Level:         level,
			Title:         fmt.Sprintf("调拨冲突预警: %s", level),
			Message:       message,
			VaultStatusID: &vaultStatus.ID,
			AllocationID:  &alloc.ID,
			IsRead:        false,
			IsResolved:    false,
			CreatedAt:     time.Now(),
		}

		if err := tx.Create(alert).Error; err != nil {
			log.Printf("Failed to create allocation alert: %v", err)
			return err
		}

		ae.wsHub.Broadcast(map[string]interface{}{
			"type":     "allocation_alert",
			"id":       alert.ID.String(),
			"level":    alert.Level,
			"title":    alert.Title,
			"message":  alert.Message,
			"time":     alert.CreatedAt.Format("2006-01-02 15:04:05"),
			"resolved": alert.IsResolved,
			"data": map[string]interface{}{
				"allocationId":     alloc.ID.String(),
				"allocationAmount": alloc.Amount,
				"collisionLevel":   level,
			},
		})

		log.Printf("ALLOCATION ALERT: [%s] %s - Amount: %.2f万", level, message, alloc.Amount/10000)
	}

	return nil
}

func (ae *AlertEngine) EvaluateAndAlert(vaultStatus *models.VaultStatus, allocations []models.Allocation) error {
	return nil
}

func (ae *AlertEngine) CheckAndAlertAllocation(vaultStatus *models.VaultStatus, alloc *models.Allocation, pendingAllocations []models.Allocation) error {
	return nil
}

func (ae *AlertEngine) GetActiveAlerts() ([]models.Alert, error) {
	var alerts []models.Alert
	err := database.DB.Where("is_resolved = ?", false).Order("created_at DESC").Find(&alerts).Error
	return alerts, err
}

func (ae *AlertEngine) ResolveAlert(id string) error {
	now := time.Now()
	result := database.DB.Model(&models.Alert{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"is_resolved": true,
			"resolved_at": now,
		})
	return result.Error
}

func (ae *AlertEngine) getAlertTitle(state string) string {
	titles := map[string]string{
		"预警":   "金库容量预警",
		"紧急":   "金库容量紧急警报",
		"紧急调拨": "金库容量紧急调拨警报",
	}
	if title, ok := titles[state]; ok {
		return title
	}
	return "金库状态变化通知"
}

func (ae *AlertEngine) getAlertMessage(state string, vaultStatus *models.VaultStatus, allocations []models.Allocation) string {
	pendingAmount := 0.0
	for _, a := range allocations {
		if a.Status == "待审批" || a.Status == "已审批" || a.Status == "在途" {
			pendingAmount += a.NetVaultImpact()
		}
	}

	projected := vaultStatus.CurrentCashWeight + pendingAmount
	usagePct := (projected / vaultStatus.TotalCapacity) * 100

	switch state {
	case "紧急调拨":
		return fmt.Sprintf("金库容量已低于物理安全库存红线！当前库存：%.2f万，安全库存：%.2f万，缺口：%.2f万。请立即启动紧急调拨程序。",
			vaultStatus.CurrentCashWeight/10000,
			vaultStatus.SafetyStockWeight/10000,
			(vaultStatus.SafetyStockWeight-vaultStatus.CurrentCashWeight)/10000)
	case "紧急":
		return fmt.Sprintf("金库容量已达紧急阈值！当前使用率：%.1f%%，预计库存：%.2f万，安全库存：%.2f万。请暂停非必要调拨，启动紧急预案。",
			usagePct, projected/10000, vaultStatus.SafetyStockWeight/10000)
	case "预警":
		return fmt.Sprintf("金库容量接近预警阈值！当前使用率：%.1f%%，预计库存：%.2f万，安全库存：%.2f万。请谨慎审批新的调拨需求。",
			usagePct, projected/10000, vaultStatus.SafetyStockWeight/10000)
	default:
		return "金库状态已恢复正常"
	}
}

func (ae *AlertEngine) GetCurrentState() string {
	ae.mu.RLock()
	defer ae.mu.RUnlock()
	return ae.lastState
}
