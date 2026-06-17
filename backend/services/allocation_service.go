package services

import (
	"cm9-backend/database"
	"cm9-backend/models"
	"errors"
	"time"
)

type AllocationService struct {
	stateMachine *StateMachine
	alertEngine  *AlertEngine
}

func NewAllocationService(sm *StateMachine, ae *AlertEngine) *AllocationService {
	return &AllocationService{
		stateMachine: sm,
		alertEngine:  ae,
	}
}

func (s *AllocationService) CreateAllocation(alloc *models.Allocation) error {
	var vaultStatus models.VaultStatus
	if err := database.DB.Order("created_at DESC").First(&vaultStatus).Error; err != nil {
		return err
	}

	pendingAllocs, err := s.GetPendingAllocations()
	if err != nil {
		return err
	}

	collision, level, msg := s.stateMachine.CheckCollision(&vaultStatus, alloc)
	if collision {
		s.alertEngine.CheckAndAlertAllocation(&vaultStatus, alloc, pendingAllocs)
		if level == "紧急调拨" {
			return errors.New("调拨冲突: " + msg)
		}
	}

	alloc.CreatedAt = time.Now()
	alloc.UpdatedAt = time.Now()
	if alloc.Status == "" {
		alloc.Status = "待审批"
	}
	if alloc.ScheduledDate.IsZero() {
		alloc.ScheduledDate = time.Now()
	}

	return database.DB.Create(alloc).Error
}

func (s *AllocationService) ApproveAllocation(id string) error {
	var alloc models.Allocation
	if err := database.DB.Where("id = ?", id).First(&alloc).Error; err != nil {
		return err
	}

	if alloc.Status != "待审批" {
		return errors.New("只有待审批的调拨可以审批")
	}

	alloc.Status = "已审批"
	alloc.UpdatedAt = time.Now()

	if err := database.DB.Save(&alloc).Error; err != nil {
		return err
	}

	return s.reevaluateVaultState()
}

func (s *AllocationService) CompleteAllocation(id string) error {
	var alloc models.Allocation
	if err := database.DB.Where("id = ?", id).First(&alloc).Error; err != nil {
		return err
	}

	if alloc.Status != "已审批" && alloc.Status != "在途" {
		return errors.New("只有已审批或在途的调拨可以完成")
	}

	var vaultStatus models.VaultStatus
	if err := database.DB.Order("created_at DESC").First(&vaultStatus).Error; err != nil {
		return err
	}

	impact := alloc.NetVaultImpact()
	vaultStatus.CurrentCashWeight += impact
	if impact < 0 {
		vaultStatus.CurrentTailBoxCount -= int(alloc.Amount / 100)
	} else {
		vaultStatus.CurrentTailBoxCount += int(alloc.Amount / 100)
	}
	vaultStatus.UpdatedAt = time.Now()

	if err := database.DB.Save(&vaultStatus).Error; err != nil {
		return err
	}

	now := time.Now()
	alloc.Status = "已完成"
	alloc.CompletedAt = &now
	alloc.UpdatedAt = now

	if err := database.DB.Save(&alloc).Error; err != nil {
		return err
	}

	return s.reevaluateVaultState()
}

func (s *AllocationService) CancelAllocation(id string) error {
	var alloc models.Allocation
	if err := database.DB.Where("id = ?", id).First(&alloc).Error; err != nil {
		return err
	}

	if alloc.Status == "已完成" {
		return errors.New("已完成的调拨不能取消")
	}

	alloc.Status = "已取消"
	alloc.UpdatedAt = time.Now()

	if err := database.DB.Save(&alloc).Error; err != nil {
		return err
	}

	return s.reevaluateVaultState()
}

func (s *AllocationService) GetPendingAllocations() ([]models.Allocation, error) {
	var allocs []models.Allocation
	err := database.DB.Where("status IN ?", []string{"待审批", "已审批", "在途"}).
		Preload("FromBranch").
		Preload("ToBranch").
		Order("created_at DESC").
		Find(&allocs).Error
	return allocs, err
}

func (s *AllocationService) GetAllAllocations(status string, direction string, startDate, endDate *time.Time) ([]models.Allocation, int64, error) {
	var allocs []models.Allocation
	var total int64

	query := database.DB.Model(&models.Allocation{})

	if status != "" {
		query = query.Where("status = ?", status)
	}
	if direction != "" {
		query = query.Where("direction = ?", direction)
	}
	if startDate != nil {
		query = query.Where("scheduled_date >= ?", *startDate)
	}
	if endDate != nil {
		query = query.Where("scheduled_date <= ?", *endDate)
	}

	query.Count(&total)

	err := query.Preload("FromBranch").
		Preload("ToBranch").
		Order("created_at DESC").
		Find(&allocs).Error

	return allocs, total, err
}

func (s *AllocationService) CalculateNetDemand() (float64, float64, error) {
	var positions []models.CashPosition
	today := time.Now().Format("2006-01-02")

	err := database.DB.Where("DATE(report_date) = ?", today).Find(&positions).Error
	if err != nil {
		return 0, 0, err
	}

	var totalIn, totalOut float64
	for _, p := range positions {
		if p.Direction == "调入" {
			totalIn += p.Amount
		} else if p.Direction == "调出" {
			totalOut += p.Amount
		}
	}

	return totalIn, totalOut, nil
}

func (s *AllocationService) reevaluateVaultState() error {
	var vaultStatus models.VaultStatus
	if err := database.DB.Order("created_at DESC").First(&vaultStatus).Error; err != nil {
		return err
	}

	pendingAllocs, err := s.GetPendingAllocations()
	if err != nil {
		return err
	}

	newState := s.stateMachine.EvaluateState(&vaultStatus, pendingAllocs)
	vaultStatus.State = newState
	vaultStatus.UpdatedAt = time.Now()

	if err := database.DB.Save(&vaultStatus).Error; err != nil {
		return err
	}

	return s.alertEngine.EvaluateAndAlert(&vaultStatus, pendingAllocs)
}
