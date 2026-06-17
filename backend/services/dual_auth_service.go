package services

import (
	"cm9-backend/database"
	"cm9-backend/models"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type DualAuthService struct{}

func NewDualAuthService() *DualAuthService {
	return &DualAuthService{}
}

func generateDynamicToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

func (das *DualAuthService) InitDualAuth(allocationID string, branchManagerCode, branchManagerName, escortCaptainCode, escortCaptainName string) (*models.DualAuthRecord, string, string, error) {
	aid, err := uuid.Parse(allocationID)
	if err != nil {
		return nil, "", "", errors.New("无效的调拨单ID")
	}

	var alloc models.Allocation
	if err := database.DB.Where("id = ?", aid).First(&alloc).Error; err != nil {
		return nil, "", "", errors.New("调拨单不存在")
	}

	if !alloc.NeedsDualAuth() {
		return nil, "", "", errors.New("该调拨单无需双人验证")
	}

	var existing models.DualAuthRecord
	if err := database.DB.Where("allocation_id = ? AND verification_status IN ?", aid, []string{"待验证", "验证中"}).First(&existing).Error; err == nil {
		return nil, "", "", errors.New("该调拨单已有进行中的验证记录")
	}

	bmToken := generateDynamicToken()
	ecToken := generateDynamicToken()

	record := &models.DualAuthRecord{
		AllocationID:       aid,
		BranchManagerCode:  branchManagerCode,
		EscortCaptainCode:  escortCaptainCode,
		BranchManagerName:  branchManagerName,
		EscortCaptainName:  escortCaptainName,
		BranchManagerToken: hashToken(bmToken),
		EscortCaptainToken: hashToken(ecToken),
		BranchManagerOK:    false,
		EscortCaptainOK:    false,
		VerificationStatus: "待验证",
		ExpiredAt:          time.Now().Add(10 * time.Minute),
		CreatedAt:          time.Now(),
	}

	if err := database.DB.Create(record).Error; err != nil {
		return nil, "", "", err
	}

	database.DB.Model(&models.Allocation{}).
		Where("id = ?", aid).
		Updates(map[string]interface{}{
			"verification_status": "待验证",
			"updated_at":          time.Now(),
		})

	return record, bmToken, ecToken, nil
}

func (das *DualAuthService) VerifyPerson(allocationID string, role string, code string, inputToken string) (*models.DualAuthRecord, error) {
	aid, err := uuid.Parse(allocationID)
	if err != nil {
		return nil, errors.New("无效的调拨单ID")
	}

	err = database.DB.Transaction(func(tx *gorm.DB) error {
		var record models.DualAuthRecord
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("allocation_id = ? AND verification_status IN ?", aid, []string{"待验证", "验证中"}).
			Order("created_at DESC").First(&record).Error; err != nil {
			return errors.New("未找到有效的验证记录")
		}

		if time.Now().After(record.ExpiredAt) {
			tx.Model(&record).Update("verification_status", "已过期")
			return errors.New("验证记录已过期，请重新发起")
		}

		hashedInput := hashToken(inputToken)

		switch role {
		case "branch_manager":
			if code != record.BranchManagerCode {
				return errors.New("网点行长工号不匹配")
			}
			if hashedInput != record.BranchManagerToken {
				return errors.New("网点行长动态密码错误")
			}
			tx.Model(&record).Updates(map[string]interface{}{
				"branch_manager_ok":    true,
				"branch_manager_input": inputToken,
				"verification_status":  "验证中",
			})
		case "escort_captain":
			if code != record.EscortCaptainCode {
				return errors.New("押运队长工号不匹配")
			}
			if hashedInput != record.EscortCaptainToken {
				return errors.New("押运队长动态密码错误")
			}
			tx.Model(&record).Updates(map[string]interface{}{
				"escort_captain_ok":    true,
				"escort_captain_input": inputToken,
				"verification_status":  "验证中",
			})
		default:
			return errors.New("无效的角色类型")
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	var updated models.DualAuthRecord
	database.DB.Where("allocation_id = ?", aid).Order("created_at DESC").First(&updated)

	if updated.BranchManagerOK && updated.EscortCaptainOK {
		now := time.Now()
		database.DB.Model(&updated).Updates(map[string]interface{}{
			"verification_status": "已验证",
			"verified_at":         now,
		})
		database.DB.Model(&models.Allocation{}).
			Where("id = ?", aid).
			Updates(map[string]interface{}{
				"verification_status": "已验证",
				"updated_at":          now,
			})
		updated.VerificationStatus = "已验证"
		updated.VerifiedAt = &now
	}

	return &updated, nil
}

func (das *DualAuthService) GetDualAuthStatus(allocationID string) (*models.DualAuthRecord, error) {
	aid, err := uuid.Parse(allocationID)
	if err != nil {
		return nil, errors.New("无效的调拨单ID")
	}

	var record models.DualAuthRecord
	if err := database.DB.Where("allocation_id = ?", aid).
		Order("created_at DESC").First(&record).Error; err != nil {
		return nil, fmt.Errorf("未找到验证记录")
	}
	return &record, nil
}

func (das *DualAuthService) IsVerified(allocationID string) bool {
	aid, err := uuid.Parse(allocationID)
	if err != nil {
		return false
	}

	var count int64
	database.DB.Model(&models.DualAuthRecord{}).
		Where("allocation_id = ? AND verification_status = ?", aid, "已验证").
		Count(&count)
	return count > 0
}
