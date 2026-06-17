package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TransportVehicle struct {
	ID          uuid.UUID  `gorm:"type:char(36);primaryKey" json:"id"`
	PlateNumber string     `gorm:"type:varchar(20);uniqueIndex;not null" json:"plateNumber"`
	DriverName  string     `gorm:"type:varchar(50)" json:"driverName"`
	GpsDeviceID string     `gorm:"type:varchar(50);index" json:"gpsDeviceId"`
	Status      string     `gorm:"type:varchar(20);default:'待命'" json:"status"`
	CurrentLat  float64    `gorm:"type:decimal(10,7)" json:"currentLat"`
	CurrentLng  float64    `gorm:"type:decimal(10,7)" json:"currentLng"`
	LastReport  *time.Time `gorm:"type:datetime" json:"lastReport"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
	GpsTracks   []GpsTrack `gorm:"foreignKey:VehicleID" json:"gpsTracks,omitempty"`
}

type GpsTrack struct {
	ID         uuid.UUID `gorm:"type:char(36);primaryKey" json:"id"`
	VehicleID  uuid.UUID `gorm:"type:char(36);index;not null" json:"vehicleId"`
	Latitude   float64   `gorm:"type:decimal(10,7);not null" json:"latitude"`
	Longitude  float64   `gorm:"type:decimal(10,7);not null" json:"longitude"`
	Speed      float64   `gorm:"type:decimal(6,2)" json:"speed"`
	Heading    float64   `gorm:"type:decimal(6,2)" json:"heading"`
	RecordedAt time.Time `gorm:"type:datetime;index;not null" json:"recordedAt"`
	CreatedAt  time.Time `json:"createdAt"`
}

type DualAuthRecord struct {
	ID                 uuid.UUID  `gorm:"type:char(36);primaryKey" json:"id"`
	AllocationID       uuid.UUID  `gorm:"type:char(36);index;not null" json:"allocationId"`
	BranchManagerCode  string     `gorm:"type:varchar(30);not null" json:"branchManagerCode"`
	EscortCaptainCode  string     `gorm:"type:varchar(30);not null" json:"escortCaptainCode"`
	BranchManagerName  string     `gorm:"type:varchar(50)" json:"branchManagerName"`
	EscortCaptainName  string     `gorm:"type:varchar(50)" json:"escortCaptainName"`
	BranchManagerToken string     `gorm:"type:varchar(100)" json:"-"`
	EscortCaptainToken string     `gorm:"type:varchar(100)" json:"-"`
	BranchManagerInput string     `gorm:"type:varchar(100)" json:"-"`
	EscortCaptainInput string     `gorm:"type:varchar(100)" json:"-"`
	BranchManagerOK    bool       `gorm:"type:tinyint(1);default:false" json:"branchManagerOk"`
	EscortCaptainOK    bool       `gorm:"type:tinyint(1);default:false" json:"escortCaptainOk"`
	VerificationStatus string     `gorm:"type:varchar(20);default:'待验证'" json:"verificationStatus"`
	VerifiedAt         *time.Time `gorm:"type:datetime" json:"verifiedAt,omitempty"`
	ExpiredAt          time.Time  `gorm:"type:datetime;not null" json:"expiredAt"`
	CreatedAt          time.Time  `json:"createdAt"`
}

func (tv *TransportVehicle) BeforeCreate(tx *gorm.DB) error {
	if tv.ID == uuid.Nil {
		tv.ID = uuid.New()
	}
	return nil
}

func (gt *GpsTrack) BeforeCreate(tx *gorm.DB) error {
	if gt.ID == uuid.Nil {
		gt.ID = uuid.New()
	}
	return nil
}

func (da *DualAuthRecord) BeforeCreate(tx *gorm.DB) error {
	if da.ID == uuid.Nil {
		da.ID = uuid.New()
	}
	return nil
}
