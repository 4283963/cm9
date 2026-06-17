package services

import (
	"cm9-backend/models"
	"sync"
)

type StateMachine struct {
	mu sync.RWMutex
}

func NewStateMachine() *StateMachine {
	return &StateMachine{}
}

func (sm *StateMachine) EvaluateState(current *models.VaultStatus, pendingAllocations []models.Allocation) string {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	projectedCashWeight := current.CurrentCashWeight
	for _, alloc := range pendingAllocations {
		if alloc.Status == "待审批" || alloc.Status == "已审批" || alloc.Status == "在途" {
			projectedCashWeight += alloc.NetVaultImpact()
		}
	}

	availableCapacity := current.TotalCapacity - current.SafetyStockWeight
	usageRatio := projectedCashWeight / current.TotalCapacity
	safetyStockBuffer := projectedCashWeight - current.SafetyStockWeight

	if safetyStockBuffer < 0 {
		return "紧急调拨"
	}
	if usageRatio >= (1 - current.CriticalThresholdRatio) {
		return "紧急"
	}
	if usageRatio >= (1 - current.WarningThresholdRatio) {
		return "预警"
	}

	_ = availableCapacity
	return "正常"
}

func (sm *StateMachine) CheckCollision(current *models.VaultStatus, allocation *models.Allocation) (bool, string, string) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	projectedCashWeight := current.CurrentCashWeight + allocation.NetVaultImpact()
	usageRatio := projectedCashWeight / current.TotalCapacity
	safetyStockBuffer := projectedCashWeight - current.SafetyStockWeight

	if safetyStockBuffer < 0 {
		return true, "紧急调拨", "该调拨将导致金库现金低于物理安全库存红线，必须紧急调整"
	}
	if usageRatio >= (1 - current.CriticalThresholdRatio) {
		return true, "紧急", "该调拨将导致金库容量接近紧急阈值"
	}
	if usageRatio >= (1 - current.WarningThresholdRatio) {
		return true, "预警", "该调拨将导致金库容量接近预警阈值"
	}

	return false, "正常", "调拨需求安全"
}

func (sm *StateMachine) CalculateProjectedCapacity(current *models.VaultStatus, pendingAllocations []models.Allocation) (float64, float64) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	projectedCashWeight := current.CurrentCashWeight
	for _, alloc := range pendingAllocations {
		if alloc.Status == "待审批" || alloc.Status == "已审批" || alloc.Status == "在途" {
			projectedCashWeight += alloc.NetVaultImpact()
		}
	}

	usageRatio := (projectedCashWeight / current.TotalCapacity) * 100
	return projectedCashWeight, usageRatio
}

func (sm *StateMachine) GetAvailableCapacity(current *models.VaultStatus, pendingAllocations []models.Allocation) float64 {
	projectedCashWeight, _ := sm.CalculateProjectedCapacity(current, pendingAllocations)
	return current.TotalCapacity - projectedCashWeight
}

func (sm *StateMachine) GetSafetyBuffer(current *models.VaultStatus, pendingAllocations []models.Allocation) float64 {
	projectedCashWeight, _ := sm.CalculateProjectedCapacity(current, pendingAllocations)
	return projectedCashWeight - current.SafetyStockWeight
}
