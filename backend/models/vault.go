package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type VaultSensorData struct {
	ID           uuid.UUID `gorm:"type:char(36);primaryKey" json:"id"`
	SensorID     string    `gorm:"type:varchar(50);index;not null" json:"sensorId"`
	CashWeight   float64   `gorm:"type:decimal(20,2)" json:"cashWeight"`
	TailBoxCount int       `gorm:"type:int" json:"tailBoxCount"`
	RecordedAt   time.Time `gorm:"type:datetime;index;not null" json:"recordedAt"`
	CreatedAt    time.Time `json:"createdAt"`
}

type VaultStatus struct {
	ID                     uuid.UUID `gorm:"type:char(36);primaryKey" json:"id"`
	TotalCapacity          float64   `gorm:"type:decimal(20,2)" json:"totalCapacity"`
	CurrentCashWeight      float64   `gorm:"type:decimal(20,2)" json:"currentCashWeight"`
	CurrentTailBoxCount    int       `gorm:"type:int" json:"currentTailBoxCount"`
	SafetyStockWeight      float64   `gorm:"type:decimal(20,2)" json:"safetyStockWeight"`
	SafetyTailBoxCount     int       `gorm:"type:int" json:"safetyTailBoxCount"`
	WarningThresholdRatio  float64   `gorm:"type:decimal(5,4)" json:"warningThresholdRatio"`
	CriticalThresholdRatio float64   `gorm:"type:decimal(5,4)" json:"criticalThresholdRatio"`
	State                  string    `gorm:"type:varchar(20);default:'正常'" json:"state"`
	Version                int       `gorm:"type:int;default:0" json:"version"`
	UpdatedAt              time.Time `json:"updatedAt"`
	CreatedAt              time.Time `json:"createdAt"`
}

type VaultBalanceLog struct {
	ID                  uuid.UUID  `gorm:"type:char(36);primaryKey" json:"id"`
	AllocationID        *uuid.UUID `gorm:"type:char(36);index" json:"allocationId,omitempty"`
	ChangeType          string     `gorm:"type:varchar(30);not null" json:"changeType"`
	BeforeCashWeight    float64    `gorm:"type:decimal(20,2);not null" json:"beforeCashWeight"`
	AfterCashWeight     float64    `gorm:"type:decimal(20,2);not null" json:"afterCashWeight"`
	DeltaCashWeight     float64    `gorm:"type:decimal(20,2);not null" json:"deltaCashWeight"`
	BeforeTailBoxCount  int        `gorm:"type:int;not null" json:"beforeTailBoxCount"`
	AfterTailBoxCount   int        `gorm:"type:int;not null" json:"afterTailBoxCount"`
	DeltaTailBoxCount   int        `gorm:"type:int;not null" json:"deltaTailBoxCount"`
	VaultVersionBefore  int        `gorm:"type:int;not null" json:"vaultVersionBefore"`
	VaultVersionAfter   int        `gorm:"type:int;not null" json:"vaultVersionAfter"`
	CreatedAt           time.Time  `json:"createdAt"`
}

func (vsd *VaultSensorData) BeforeCreate(tx *gorm.DB) error {
	if vsd.ID == uuid.Nil {
		vsd.ID = uuid.New()
	}
	return nil
}

func (vs *VaultStatus) BeforeCreate(tx *gorm.DB) error {
	if vs.ID == uuid.Nil {
		vs.ID = uuid.New()
	}
	return nil
}

func (vs *VaultStatus) UsagePercentage() float64 {
	if vs.TotalCapacity == 0 {
		return 0
	}
	return (vs.CurrentCashWeight / vs.TotalCapacity) * 100
}
