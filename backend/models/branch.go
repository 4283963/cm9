package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Branch struct {
	ID        uuid.UUID `gorm:"type:char(36);primaryKey" json:"id"`
	Name      string    `gorm:"type:varchar(100);not null" json:"name"`
	Code      string    `gorm:"type:varchar(20);uniqueIndex;not null" json:"code"`
	Area      string    `gorm:"type:varchar(50)" json:"area"`
	Address   string    `gorm:"type:varchar(255)" json:"address"`
	Status    string    `gorm:"type:varchar(20);default:'营业中'" json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type CashPosition struct {
	ID             uuid.UUID `gorm:"type:char(36);primaryKey" json:"id"`
	BranchID       uuid.UUID `gorm:"type:char(36);index;not null" json:"branchId"`
	ReportDate     time.Time `gorm:"type:date;index;not null" json:"reportDate"`
	OpeningBalance float64   `gorm:"type:decimal(20,2)" json:"openingBalance"`
	ClosingBalance float64   `gorm:"type:decimal(20,2)" json:"closingBalance"`
	CashIn         float64   `gorm:"type:decimal(20,2)" json:"cashIn"`
	CashOut        float64   `gorm:"type:decimal(20,2)" json:"cashOut"`
	NetPosition    float64   `gorm:"type:decimal(20,2)" json:"netPosition"`
	Direction      string    `gorm:"type:varchar(10)" json:"direction"`
	Amount         float64   `gorm:"type:decimal(20,2)" json:"amount"`
	Status         string    `gorm:"type:varchar(20);default:'待审核'" json:"status"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`

	Branch Branch `gorm:"foreignKey:BranchID" json:"branch,omitempty"`
}

func (b *Branch) BeforeCreate(tx *gorm.DB) error {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	return nil
}

func (cp *CashPosition) BeforeCreate(tx *gorm.DB) error {
	if cp.ID == uuid.Nil {
		cp.ID = uuid.New()
	}
	if cp.Direction == "调入" {
		cp.Amount = cp.NetPosition
	} else if cp.Direction == "调出" {
		cp.Amount = -cp.NetPosition
	}
	return nil
}
