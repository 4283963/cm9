package handlers

import (
	"cm9-backend/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type DualAuthHandler struct {
	dualAuthSvc *services.DualAuthService
}

func NewDualAuthHandler(das *services.DualAuthService) *DualAuthHandler {
	return &DualAuthHandler{dualAuthSvc: das}
}

func (h *DualAuthHandler) InitDualAuth(c *gin.Context) {
	var req struct {
		AllocationID      string `json:"allocationId" binding:"required"`
		BranchManagerCode string `json:"branchManagerCode" binding:"required"`
		BranchManagerName string `json:"branchManagerName" binding:"required"`
		EscortCaptainCode string `json:"escortCaptainCode" binding:"required"`
		EscortCaptainName string `json:"escortCaptainName" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error(), "data": nil})
		return
	}

	record, bmToken, ecToken, err := h.dualAuthSvc.InitDualAuth(
		req.AllocationID,
		req.BranchManagerCode,
		req.BranchManagerName,
		req.EscortCaptainCode,
		req.EscortCaptainName,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error(), "data": nil})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "双人验证已发起，动态密码已生成",
		"data": gin.H{
			"recordId":           record.ID,
			"verificationStatus": record.VerificationStatus,
			"expiredAt":          record.ExpiredAt,
			"branchManagerToken": bmToken,
			"escortCaptainToken": ecToken,
			"branchManagerOk":    false,
			"escortCaptainOk":    false,
		},
	})
}

func (h *DualAuthHandler) VerifyPerson(c *gin.Context) {
	var req struct {
		AllocationID string `json:"allocationId" binding:"required"`
		Role         string `json:"role" binding:"required,oneof=branch_manager escort_captain"`
		Code         string `json:"code" binding:"required"`
		Token        string `json:"token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error(), "data": nil})
		return
	}

	record, err := h.dualAuthSvc.VerifyPerson(req.AllocationID, req.Role, req.Code, req.Token)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error(), "data": nil})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "验证成功",
		"data": gin.H{
			"verificationStatus": record.VerificationStatus,
			"branchManagerOk":    record.BranchManagerOK,
			"escortCaptainOk":    record.EscortCaptainOK,
			"verifiedAt":         record.VerifiedAt,
		},
	})
}

func (h *DualAuthHandler) GetDualAuthStatus(c *gin.Context) {
	allocationID := c.Param("allocationId")

	record, err := h.dualAuthSvc.GetDualAuthStatus(allocationID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": err.Error(), "data": nil})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"id":                 record.ID,
			"allocationId":       record.AllocationID,
			"branchManagerCode":  record.BranchManagerCode,
			"branchManagerName":  record.BranchManagerName,
			"escortCaptainCode":  record.EscortCaptainCode,
			"escortCaptainName":  record.EscortCaptainName,
			"branchManagerOk":    record.BranchManagerOK,
			"escortCaptainOk":    record.EscortCaptainOK,
			"verificationStatus": record.VerificationStatus,
			"expiredAt":          record.ExpiredAt,
			"verifiedAt":         record.VerifiedAt,
			"createdAt":          record.CreatedAt,
		},
	})
}
