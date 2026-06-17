package handlers

import (
	"cm9-backend/models"
	"cm9-backend/services"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AllocationHandler struct {
	service *services.AllocationService
}

func NewAllocationHandler(svc *services.AllocationService) *AllocationHandler {
	return &AllocationHandler{service: svc}
}

func (h *AllocationHandler) GetAllocations(c *gin.Context) {
	status := c.Query("status")
	direction := c.Query("direction")
	startDateStr := c.Query("startDate")
	endDateStr := c.Query("endDate")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))

	var startDate, endDate *time.Time
	if startDateStr != "" {
		if t, err := time.Parse("2006-01-02", startDateStr); err == nil {
			startDate = &t
		}
	}
	if endDateStr != "" {
		if t, err := time.Parse("2006-01-02", endDateStr); err == nil {
			endDate = &t
		}
	}

	allocs, total, err := h.service.GetAllAllocations(status, direction, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error(), "data": nil})
		return
	}

	offset := (page - 1) * pageSize
	end := offset + pageSize
	if end > len(allocs) {
		end = len(allocs)
	}
	var pageData []models.Allocation
	if offset < len(allocs) {
		pageData = allocs[offset:end]
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"message": "success",
		"data": gin.H{
			"list":     pageData,
			"total":    total,
			"page":     page,
			"pageSize": pageSize,
		},
	})
}

func (h *AllocationHandler) CreateAllocation(c *gin.Context) {
	var req struct {
		FromBranchID  string `json:"fromBranchId"`
		ToBranchID    string `json:"toBranchId"`
		FromVault     bool   `json:"fromVault"`
		ToVault       bool   `json:"toVault"`
		Amount        float64 `json:"amount" binding:"required,gt=0"`
		Direction     string `json:"direction" binding:"required,oneof=调入 调出"`
		ScheduledDate string `json:"scheduledDate"`
		Remarks       string `json:"remarks"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error(), "data": nil})
		return
	}

	alloc := &models.Allocation{
		FromVault: req.FromVault,
		ToVault:   req.ToVault,
		Amount:    req.Amount,
		Direction: req.Direction,
		Remarks:   req.Remarks,
	}

	if req.FromBranchID != "" {
		id, err := uuid.Parse(req.FromBranchID)
		if err == nil {
			alloc.FromBranchID = &id
		}
	}
	if req.ToBranchID != "" {
		id, err := uuid.Parse(req.ToBranchID)
		if err == nil {
			alloc.ToBranchID = &id
		}
	}
	if req.ScheduledDate != "" {
		if t, err := time.Parse("2006-01-02", req.ScheduledDate); err == nil {
			alloc.ScheduledDate = t
		}
	}

	if err := h.service.CreateAllocation(alloc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error(), "data": nil})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "创建成功", "data": alloc})
}

func (h *AllocationHandler) ApproveAllocation(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.ApproveAllocation(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "审批成功", "data": nil})
}

func (h *AllocationHandler) CompleteAllocation(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.CompleteAllocation(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "完成成功", "data": nil})
}

func (h *AllocationHandler) CancelAllocation(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.CancelAllocation(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "取消成功", "data": nil})
}

func (h *AllocationHandler) GetNetDemand(c *gin.Context) {
	totalIn, totalOut, err := h.service.CalculateNetDemand()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"message": "success",
		"data": gin.H{
			"totalIn":  totalIn,
			"totalOut": totalOut,
			"netDemand": totalIn - totalOut,
		},
	})
}
