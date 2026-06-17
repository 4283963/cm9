package seed

import (
	"cm9-backend/database"
	"cm9-backend/models"
	"log"
	"math/rand"
	"time"

	"github.com/google/uuid"
)

func InitSeedData() {
	initBranches()
	initVaultStatus()
	initDemoData()
}

func initBranches() {
	var count int64
	database.DB.Model(&models.Branch{}).Count(&count)
	if count > 0 {
		return
	}

	branches := []models.Branch{
		{
			Name:    "城东支行",
			Code:    "CD001",
			Area:    "城东区",
			Address: "城东区东大街88号",
			Status:  "营业中",
		},
		{
			Name:    "城西支行",
			Code:    "CX002",
			Area:    "城西区",
			Address: "城西区西大街156号",
			Status:  "营业中",
		},
		{
			Name:    "城南支行",
			Code:    "CN003",
			Area:    "城南区",
			Address: "城南区南京路223号",
			Status:  "营业中",
		},
		{
			Name:    "城北支行",
			Code:    "CB004",
			Area:    "城北区",
			Address: "城北区北京路99号",
			Status:  "营业中",
		},
		{
			Name:    "中心支行",
			Code:    "ZX005",
			Area:    "市中心",
			Address: "市中心金融大道1号",
			Status:  "营业中",
		},
	}

	for i := range branches {
		branches[i].ID = uuid.New()
		branches[i].CreatedAt = time.Now()
		branches[i].UpdatedAt = time.Now()
		if err := database.DB.Create(&branches[i]).Error; err != nil {
			log.Printf("Failed to create branch %s: %v", branches[i].Name, err)
		}
	}

	log.Println("Branches seed data initialized")
}

func initVaultStatus() {
	var count int64
	database.DB.Model(&models.VaultStatus{}).Count(&count)
	if count > 0 {
		return
	}

	vaultStatus := &models.VaultStatus{
		TotalCapacity:          50000000,
		CurrentCashWeight:      30000000,
		CurrentTailBoxCount:    150,
		SafetyStockWeight:      8000000,
		SafetyTailBoxCount:     50,
		WarningThresholdRatio:  0.3,
		CriticalThresholdRatio: 0.2,
		State:                  "正常",
		Version:                0,
		CreatedAt:              time.Now(),
		UpdatedAt:              time.Now(),
	}

	if err := database.DB.Create(vaultStatus).Error; err != nil {
		log.Printf("Failed to create vault status: %v", err)
		return
	}

	log.Println("Vault status seed data initialized")
}

func initDemoData() {
	var positions []models.CashPosition
	database.DB.Where("DATE(report_date) >= ?", time.Now().AddDate(0, 0, -6).Format("2006-01-02")).Find(&positions)
	if len(positions) > 20 {
		return
	}

	var branches []models.Branch
	database.DB.Find(&branches)
	if len(branches) == 0 {
		return
	}

	for i := 6; i >= 0; i-- {
		date := time.Now().AddDate(0, 0, -i)
		for _, branch := range branches {
			opening := 500000 + rand.Float64()*1000000
			cashIn := 200000 + rand.Float64()*800000
			cashOut := 150000 + rand.Float64()*900000
			closing := opening + cashIn - cashOut
			netPos := closing - opening + cashOut - cashIn

			direction := "调入"
			if netPos < 0 {
				direction = "调出"
			}

			amount := netPos
			if direction == "调出" {
				amount = -netPos
			}

			position := &models.CashPosition{
				BranchID:       branch.ID,
				ReportDate:     date,
				OpeningBalance: opening,
				ClosingBalance: closing,
				CashIn:         cashIn,
				CashOut:        cashOut,
				NetPosition:    netPos,
				Direction:      direction,
				Amount:         amount,
				Status:         "已审核",
				CreatedAt:      date,
				UpdatedAt:      date,
			}
			database.DB.Create(position)
		}
	}

	for i := 5; i >= 0; i-- {
		date := time.Now().AddDate(0, 0, -i)
		fromVault := i%2 == 0
		amount := 100000 + rand.Float64()*500000
		direction := "调入"
		if fromVault {
			direction = "调出"
		}

		status := "已完成"
		if i <= 1 {
			status = "待审批"
		} else if i <= 2 {
			status = "已审批"
		}

		var fromBranchID, toBranchID *uuid.UUID
		if len(branches) >= 2 {
			idx1 := rand.Intn(len(branches))
			idx2 := rand.Intn(len(branches))
			for idx2 == idx1 {
				idx2 = rand.Intn(len(branches))
			}
			if !fromVault {
				fromBranchID = &branches[idx1].ID
			}
			if fromVault {
				toBranchID = &branches[idx2].ID
			} else {
				toBranchID = &branches[idx2].ID
			}
		}

		alloc := &models.Allocation{
			FromBranchID:  fromBranchID,
			ToBranchID:    toBranchID,
			FromVault:     fromVault,
			ToVault:       !fromVault,
			Amount:        amount,
			Direction:     direction,
			Status:        status,
			ScheduledDate: date,
			CreatedAt:     date,
			UpdatedAt:     date,
		}
		if status == "已完成" {
			now := date.Add(time.Hour * 12)
			alloc.CompletedAt = &now
		}
		database.DB.Create(alloc)
	}

	for i := 47; i >= 0; i-- {
		recordedAt := time.Now().Add(time.Minute * time.Duration(-i*30))
		cashWeight := 28000000 + rand.Float64()*4000000
		tailBoxCount := 140 + rand.Intn(20)

		sensor := &models.VaultSensorData{
			SensorID:     "GW-SENSOR-001",
			CashWeight:   cashWeight,
			TailBoxCount: tailBoxCount,
			RecordedAt:   recordedAt,
			CreatedAt:    recordedAt,
		}
		database.DB.Create(sensor)
	}

	log.Println("Demo data initialized")
}
