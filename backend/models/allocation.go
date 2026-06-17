package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Allocation struct {
	ID                 uuid.UUID      `gorm:"type:char(36);primaryKey" json:"id"`
	FromBranchID       *uuid.UUID     `gorm:"type:char(36);index" json:"fromBranchId,omitempty"`
	ToBranchID         *uuid.UUID     `gorm:"type:char(36);index" json:"toBranchId,omitempty"`
	FromVault          bool           `gorm:"type:tinyint(1);default:false" json:"fromVault"`
	ToVault            bool           `gorm:"type:tinyint(1);default:false" json:"toVault"`
	Amount             float64        `gorm:"type:decimal(20,2)" json:"amount"`
	Direction          string         `gorm:"type:varchar(10)" json:"direction"`
	Status             string         `gorm:"type:varchar(20);default:'待审批'" json:"status"`
	VerificationStatus string         `gorm:"type:varchar(20);default:'无需验证'" json:"verificationStatus"`
	VehicleID          *uuid.UUID     `gorm:"type:char(36);index" json:"vehicleId,omitempty"`
	ScheduledDate      time.Time      `gorm:"type:date;index" json:"scheduledDate"`
	CompletedAt        *time.Time     `gorm:"type:datetime" json:"completedAt,omitempty"`
	Remarks            string         `gorm:"type:varchar(255)" json:"remarks,omitempty"`
	CreatedAt          time.Time      `json:"createdAt"`
	UpdatedAt          time.Time      `json:"updatedAt"`

	FromBranch  *Branch            `gorm:"foreignKey:FromBranchID" json:"fromBranch,omitempty"`
	ToBranch    *Branch            `gorm:"foreignKey:ToBranchID" json:"toBranch,omitempty"`
	Vehicle     *TransportVehicle  `gorm:"foreignKey:VehicleID" json:"vehicle,omitempty"`
	DualAuth    *DualAuthRecord    `gorm:"foreignKey:AllocationID" json:"dualAuth,omitempty"`
}

func (a *Allocation) BeforeCreate(tx *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}

func (a *Allocation) IsFromVault() bool {
	return a.FromVault
}

func (a *Allocation) IsToVault() bool {
	return a.ToVault
}

func (a *Allocation) NetVaultImpact() float64 {
	if a.FromVault && !a.ToVault {
		return -a.Amount
	}
	if !a.FromVault && a.ToVault {
		return a.Amount
	}
	return 0
}

func (a *Allocation) NeedsDualAuth() bool {
	return a.FromVault || a.ToVault
}
