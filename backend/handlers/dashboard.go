package handlers

import (
	"cm9-backend/database"
	"cm9-backend/models"
	"cm9-backend/services"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	allocationSvc *services.AllocationService
	alertEngine   *services.AlertEngine
}

func NewDashboardHandler(as *services.AllocationService, ae *services.AlertEngine) *DashboardHandler {
	return &DashboardHandler{
		allocationSvc: as,
		alertEngine:   ae,
	}
}

func (h *DashboardHandler) GetOverview(c *gin.Context) {
	var vaultStatus models.VaultStatus
	database.DB.Order("created_at DESC").First(&vaultStatus)

	pendingAllocs, _ := h.allocationSvc.GetPendingAllocations()
	activeAlerts, _ := h.alertEngine.GetActiveAlerts()

	today := time.Now().Format("2006-01-02")
	var todayTotal float64
	database.DB.Model(&models.Allocation{}).
		Where("DATE(scheduled_date) = ? AND status IN ?", today, []string{"已完成", "在途"}).
		Select("IFNULL(SUM(amount), 0)").Scan(&todayTotal)

	totalIn, totalOut, _ := h.allocationSvc.CalculateNetDemand()

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"message": "success",
		"data": gin.H{
			"vaultState":          vaultStatus.State,
			"currentCashWeight":   vaultStatus.CurrentCashWeight,
			"totalCapacity":       vaultStatus.TotalCapacity,
			"usagePercentage":     vaultStatus.UsagePercentage(),
			"safetyStockWeight":   vaultStatus.SafetyStockWeight,
			"pendingAllocations":  len(pendingAllocs),
			"activeAlerts":        len(activeAlerts),
			"todayTotalAmount":    todayTotal / 10000,
			"todayInAmount":       totalIn / 10000,
			"todayOutAmount":      totalOut / 10000,
			"netDemand":           (totalIn - totalOut) / 10000,
			"pendingAmount":       calculatePendingAmount(pendingAllocs) / 10000,
		},
	})
}

func (h *DashboardHandler) GetTrends(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "7"))

	dates := make([]string, 0, days)
	inAmounts := make([]float64, 0, days)
	outAmounts := make([]float64, 0, days)
	vaultRates := make([]float64, 0, days)

	for i := days - 1; i >= 0; i-- {
		date := time.Now().AddDate(0, 0, -i).Format("2006-01-02")
		dates = append(dates, time.Now().AddDate(0, 0, -i).Format("01-02"))

		var dayIn, dayOut float64
		database.DB.Model(&models.Allocation{}).
			Where("DATE(scheduled_date) = ? AND direction = ? AND status IN ?", date, "调入", []string{"已完成", "在途"}).
			Select("IFNULL(SUM(amount), 0)").Scan(&dayIn)
		database.DB.Model(&models.Allocation{}).
			Where("DATE(scheduled_date) = ? AND direction = ? AND status IN ?", date, "调出", []string{"已完成", "在途"}).
			Select("IFNULL(SUM(amount), 0)").Scan(&dayOut)

		inAmounts = append(inAmounts, dayIn/10000)
		outAmounts = append(outAmounts, dayOut/10000)

		var vaultStatus models.VaultStatus
		if database.DB.Where("DATE(updated_at) <= ?", date).Order("updated_at DESC").First(&vaultStatus).Error == nil {
			vaultRates = append(vaultRates, vaultStatus.UsagePercentage())
		} else {
			vaultRates = append(vaultRates, 60)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"message": "success",
		"data": gin.H{
			"dates":       dates,
			"inAmounts":   inAmounts,
			"outAmounts":  outAmounts,
			"vaultRates":  vaultRates,
		},
	})
}

func (h *DashboardHandler) GetBranchRanking(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	type BranchRank struct {
		BranchID   string  `json:"branchId"`
		BranchName string  `json:"branchName"`
		Area       string  `json:"area"`
		TotalIn    float64 `json:"totalIn"`
		TotalOut   float64 `json:"totalOut"`
		NetAmount  float64 `json:"netAmount"`
		Count      int64   `json:"count"`
	}

	var ranks []BranchRank

	rows, err := database.DB.Table("cash_positions cp").
		Select("cp.branch_id, b.name as branch_name, b.area, " +
			"SUM(CASE WHEN cp.direction = '调入' THEN cp.amount ELSE 0 END) as total_in, " +
			"SUM(CASE WHEN cp.direction = '调出' THEN cp.amount ELSE 0 END) as total_out, " +
			"SUM(CASE WHEN cp.direction = '调入' THEN cp.amount ELSE -cp.amount END) as net_amount, " +
			"COUNT(*) as count").
		Joins("LEFT JOIN branches b ON cp.branch_id = b.id").
		Where("DATE(cp.report_date) >= ?", time.Now().AddDate(0, 0, -7).Format("2006-01-02")).
		Group("cp.branch_id, b.name, b.area").
		Order("net_amount DESC").
		Limit(limit).
		Rows()

	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var r BranchRank
			rows.Scan(&r.BranchID, &r.BranchName, &r.Area, &r.TotalIn, &r.TotalOut, &r.NetAmount, &r.Count)
			r.TotalIn = r.TotalIn / 10000
			r.TotalOut = r.TotalOut / 10000
			r.NetAmount = r.NetAmount / 10000
			ranks = append(ranks, r)
		}
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success", "data": ranks})
}

func calculatePendingAmount(allocs []models.Allocation) float64 {
	total := 0.0
	for _, a := range allocs {
		if a.Status == "待审批" || a.Status == "已审批" || a.Status == "在途" {
			total += a.Amount
		}
	}
	return total
}
