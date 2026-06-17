package services

import (
	"cm9-backend/database"
	"cm9-backend/models"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const maxRetries = 10

var ErrOptimisticLockConflict = errors.New("金库余额更新冲突：乐观锁版本不匹配")

type AllocationService struct {
	stateMachine *StateMachine
	alertEngine  *AlertEngine
	dualAuthSvc  *DualAuthService
}

func NewAllocationService(sm *StateMachine, ae *AlertEngine, das *DualAuthService) *AllocationService {
	return &AllocationService{
		stateMachine: sm,
		alertEngine:  ae,
		dualAuthSvc:  das,
	}
}

func (s *AllocationService) lockVaultStatus(tx *gorm.DB) (*models.VaultStatus, error) {
	var vaultStatus models.VaultStatus
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Order("created_at DESC").First(&vaultStatus).Error; err != nil {
		return nil, err
	}
	return &vaultStatus, nil
}

func (s *AllocationService) updateVaultWithOptimisticLock(tx *gorm.DB, vaultStatus *models.VaultStatus, deltaCash float64, deltaTailBox int, changeType string, allocationID *uuid.UUID) error {
	beforeCash := vaultStatus.CurrentCashWeight
	beforeTailBox := vaultStatus.CurrentTailBoxCount
	versionBefore := vaultStatus.Version

	vaultStatus.CurrentCashWeight += deltaCash
	vaultStatus.CurrentTailBoxCount += deltaTailBox
	vaultStatus.UpdatedAt = time.Now()
	vaultStatus.Version++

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
		return ErrOptimisticLockConflict
	}

	balanceLog := &models.VaultBalanceLog{
		ID:                 uuid.New(),
		AllocationID:       allocationID,
		ChangeType:         changeType,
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
		return fmt.Errorf("写入余额流水失败: %w", err)
	}

	return nil
}

func (s *AllocationService) reevaluateInTx(tx *gorm.DB, vaultStatus *models.VaultStatus) error {
	var pendingAllocs []models.Allocation
	if err := tx.Where("status IN ?", []string{"待审批", "已审批", "在途"}).
		Find(&pendingAllocs).Error; err != nil {
		return err
	}

	newState := s.stateMachine.EvaluateState(vaultStatus, pendingAllocs)
	vaultStatus.State = newState

	return s.alertEngine.EvaluateAndAlertInTx(tx, vaultStatus, pendingAllocs)
}

func (s *AllocationService) retryTx(fn func(tx *gorm.DB) error) error {
	var lastErr error
	for i := 0; i < maxRetries; i++ {
		err := database.DB.Transaction(fn)
		if err == nil {
			return nil
		}
		if errors.Is(err, ErrOptimisticLockConflict) {
			lastErr = err
			time.Sleep(time.Duration(i+1) * 50 * time.Millisecond)
			continue
		}
		return err
	}
	return fmt.Errorf("重试%d次后仍失败: %w", maxRetries, lastErr)
}

func (s *AllocationService) CreateAllocation(alloc *models.Allocation) error {
	return s.retryTx(func(tx *gorm.DB) error {
		vaultStatus, err := s.lockVaultStatus(tx)
		if err != nil {
			return err
		}

		var pendingAllocs []models.Allocation
		if err := tx.Where("status IN ?", []string{"待审批", "已审批", "在途"}).
			Find(&pendingAllocs).Error; err != nil {
			return err
		}

		projectedCash := vaultStatus.CurrentCashWeight
		for _, pa := range pendingAllocs {
			projectedCash += pa.NetVaultImpact()
		}
		projectedCash += alloc.NetVaultImpact()

		projectedVault := *vaultStatus
		projectedVault.CurrentCashWeight = projectedCash

		collision, level, msg := s.stateMachine.CheckCollision(&projectedVault, alloc)
		if collision {
			s.alertEngine.CheckAndAlertAllocationInTx(tx, vaultStatus, alloc, pendingAllocs)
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
		if alloc.NeedsDualAuth() {
			alloc.VerificationStatus = "待验证"
		} else {
			alloc.VerificationStatus = "无需验证"
		}

		if err := tx.Create(alloc).Error; err != nil {
			return err
		}

		return s.reevaluateInTx(tx, vaultStatus)
	})
}

func (s *AllocationService) ApproveAllocation(id string) error {
	return s.retryTx(func(tx *gorm.DB) error {
		var alloc models.Allocation
		if err := tx.Where("id = ?", id).First(&alloc).Error; err != nil {
			return err
		}

		if alloc.Status != "待审批" {
			return errors.New("只有待审批的调拨可以审批")
		}

		alloc.Status = "在途"
		alloc.UpdatedAt = time.Now()

		if alloc.NeedsDualAuth() {
			alloc.VerificationStatus = "待验证"
		}

		if err := tx.Save(&alloc).Error; err != nil {
			return err
		}

		vaultStatus, err := s.lockVaultStatus(tx)
		if err != nil {
			return err
		}

		return s.reevaluateInTx(tx, vaultStatus)
	})
}

func (s *AllocationService) CompleteAllocation(id string) error {
	return s.retryTx(func(tx *gorm.DB) error {
		var alloc models.Allocation
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", id).First(&alloc).Error; err != nil {
			return err
		}

		if alloc.Status != "在途" {
			return errors.New("只有在途的调拨可以完成")
		}

		if alloc.NeedsDualAuth() && alloc.VerificationStatus != "已验证" {
			return errors.New("该调拨单尚未通过双人密钥验证，无法完成入库")
		}

		vaultStatus, err := s.lockVaultStatus(tx)
		if err != nil {
			return err
		}

		impact := alloc.NetVaultImpact()
		deltaTailBox := 0
		if impact < 0 {
			deltaTailBox = -int(alloc.Amount / 100)
		} else {
			deltaTailBox = int(alloc.Amount / 100)
		}

		changeType := "调拨完成"
		if alloc.FromVault && !alloc.ToVault {
			changeType = "金库调出"
		} else if !alloc.FromVault && alloc.ToVault {
			changeType = "网点缴存"
		}

		if err := s.updateVaultWithOptimisticLock(tx, vaultStatus, impact, deltaTailBox, changeType, &alloc.ID); err != nil {
			return err
		}

		now := time.Now()
		alloc.Status = "已完成"
		alloc.CompletedAt = &now
		alloc.UpdatedAt = now

		if err := tx.Save(&alloc).Error; err != nil {
			return err
		}

		return s.reevaluateInTx(tx, vaultStatus)
	})
}

func (s *AllocationService) CancelAllocation(id string) error {
	return s.retryTx(func(tx *gorm.DB) error {
		var alloc models.Allocation
		if err := tx.Where("id = ?", id).First(&alloc).Error; err != nil {
			return err
		}

		if alloc.Status == "已完成" {
			return errors.New("已完成的调拨不能取消")
		}

		alloc.Status = "已取消"
		alloc.UpdatedAt = time.Now()

		if err := tx.Save(&alloc).Error; err != nil {
			return err
		}

		vaultStatus, err := s.lockVaultStatus(tx)
		if err != nil {
			return err
		}

		return s.reevaluateInTx(tx, vaultStatus)
	})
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
