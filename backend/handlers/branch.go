package handlers

import (
	"cm9-backend/database"
	"cm9-backend/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type BranchHandler struct{}

func NewBranchHandler() *BranchHandler {
	return &BranchHandler{}
}

func (h *BranchHandler) GetBranches(c *gin.Context) {
	var branches []models.Branch
	if err := database.DB.Order("name ASC").Find(&branches).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success", "data": branches})
}

func (h *BranchHandler) ReportCashPosition(c *gin.Context) {
	var req struct {
		BranchID       string    `json:"branchId" binding:"required"`
		ReportDate     string    `json:"reportDate" binding:"required"`
		OpeningBalance float64   `json:"openingBalance"`
		ClosingBalance float64   `json:"closingBalance"`
		CashIn         float64   `json:"cashIn"`
		CashOut        float64   `json:"cashOut"`
		NetPosition    float64   `json:"netPosition"`
		Direction      string    `json:"direction" binding:"required,oneof=调入 调出"`
		Amount         float64   `json:"amount"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error(), "data": nil})
		return
	}

	branchID, err := uuid.Parse(req.BranchID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的网点ID", "data": nil})
		return
	}

	reportDate, err := time.Parse("2006-01-02", req.ReportDate)
	if err != nil {
		reportDate = time.Now()
	}

	netPos := req.NetPosition
	if netPos == 0 {
		netPos = req.ClosingBalance - req.OpeningBalance + req.CashOut - req.CashIn
	}

	amount := req.Amount
	if amount == 0 {
		if req.Direction == "调入" {
			amount = netPos
		} else {
			amount = -netPos
		}
	}

	position := &models.CashPosition{
		BranchID:       branchID,
		ReportDate:     reportDate,
		OpeningBalance: req.OpeningBalance,
		ClosingBalance: req.ClosingBalance,
		CashIn:         req.CashIn,
		CashOut:        req.CashOut,
		NetPosition:    netPos,
		Direction:      req.Direction,
		Amount:         amount,
		Status:         "待审核",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := database.DB.Create(position).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error(), "data": nil})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "上报成功", "data": position})
}

func (h *BranchHandler) GetBranchPositions(c *gin.Context) {
	branchID := c.Query("branchId")
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))

	query := database.DB.Model(&models.CashPosition{}).Preload("Branch")

	if branchID != "" {
		query = query.Where("branch_id = ?", branchID)
	}
	if startDate != "" {
		query = query.Where("DATE(report_date) >= ?", startDate)
	}
	if endDate != "" {
		query = query.Where("DATE(report_date) <= ?", endDate)
	}

	var total int64
	query.Count(&total)

	var positions []models.CashPosition
	offset := (page - 1) * pageSize
	if err := query.Order("report_date DESC, created_at DESC").
		Offset(offset).Limit(pageSize).Find(&positions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error(), "data": nil})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"message": "success",
		"data": gin.H{
			"list":     positions,
			"total":    total,
			"page":     page,
			"pageSize": pageSize,
		},
	})
}

func (h *BranchHandler) GetBranchByID(c *gin.Context) {
	id := c.Param("id")
	var branch models.Branch
	if err := database.DB.Where("id = ?", id).First(&branch).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "网点不存在", "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success", "data": branch})
}
