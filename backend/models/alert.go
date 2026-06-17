package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Alert struct {
	ID            uuid.UUID  `gorm:"type:char(36);primaryKey" json:"id"`
	Level         string     `gorm:"type:varchar(20);index;not null" json:"level"`
	Title         string     `gorm:"type:varchar(200);not null" json:"title"`
	Message       string     `gorm:"type:text" json:"message"`
	VaultStatusID *uuid.UUID `gorm:"type:char(36);index" json:"vaultStatusId,omitempty"`
	AllocationID  *uuid.UUID `gorm:"type:char(36);index" json:"allocationId,omitempty"`
	IsRead        bool       `gorm:"type:tinyint(1);default:false" json:"isRead"`
	IsResolved    bool       `gorm:"type:tinyint(1);default:false;index" json:"isResolved"`
	CreatedAt     time.Time  `gorm:"index" json:"createdAt"`
	ResolvedAt    *time.Time `gorm:"type:datetime" json:"resolvedAt,omitempty"`
}

func (a *Alert) BeforeCreate(tx *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}
