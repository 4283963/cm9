package handlers

import (
	"cm9-backend/services"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type TransportHandler struct {
	transportSvc *services.TransportService
}

func NewTransportHandler(ts *services.TransportService) *TransportHandler {
	return &TransportHandler{transportSvc: ts}
}

func (h *TransportHandler) GetVehicles(c *gin.Context) {
	vehicles, err := h.transportSvc.GetVehicles()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success", "data": vehicles})
}

func (h *TransportHandler) CreateVehicle(c *gin.Context) {
	var req struct {
		PlateNumber string `json:"plateNumber" binding:"required"`
		DriverName  string `json:"driverName"`
		GpsDeviceID string `json:"gpsDeviceId"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error(), "data": nil})
		return
	}

	vehicle := &services.VehicleInput{
		PlateNumber: req.PlateNumber,
		DriverName:  req.DriverName,
		GpsDeviceID: req.GpsDeviceID,
	}
	if err := h.transportSvc.CreateVehicleFromInput(vehicle); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "创建成功", "data": nil})
}

func (h *TransportHandler) ReportGps(c *gin.Context) {
	var req struct {
		VehicleID string  `json:"vehicleId" binding:"required"`
		Latitude  float64 `json:"latitude" binding:"required"`
		Longitude float64 `json:"longitude" binding:"required"`
		Speed     float64 `json:"speed"`
		Heading   float64 `json:"heading"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error(), "data": nil})
		return
	}

	track, err := h.transportSvc.ReportGps(req.VehicleID, req.Latitude, req.Longitude, req.Speed, req.Heading)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "GPS上报成功", "data": track})
}

func (h *TransportHandler) GetGpsTracks(c *gin.Context) {
	vehicleID := c.Param("vehicleId")
	sinceStr := c.Query("since")

	var since time.Time
	if sinceStr != "" {
		if t, err := time.Parse(time.RFC3339, sinceStr); err == nil {
			since = t
		}
	}

	tracks, err := h.transportSvc.GetGpsTracks(vehicleID, since)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "success", "data": tracks})
}

func (h *TransportHandler) DispatchVehicle(c *gin.Context) {
	var req struct {
		VehicleID    string `json:"vehicleId" binding:"required"`
		AllocationID string `json:"allocationId" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error(), "data": nil})
		return
	}

	if err := h.transportSvc.DispatchVehicle(req.VehicleID, req.AllocationID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "运钞车已派出", "data": nil})
}

func (h *TransportHandler) MarkArrived(c *gin.Context) {
	vehicleID := c.Param("vehicleId")
	if err := h.transportSvc.MarkArrived(vehicleID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "已标记到达", "data": nil})
}

func (h *TransportHandler) CheckArrival(c *gin.Context) {
	vehicleID := c.Param("vehicleId")
	lat, _ := strconv.ParseFloat(c.Query("lat"), 64)
	lng, _ := strconv.ParseFloat(c.Query("lng"), 64)
	radius, _ := strconv.ParseFloat(c.DefaultQuery("radius", "0.5"), 64)

	arrived, dist := h.transportSvc.CheckArrival(vehicleID, lat, lng, radius)
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": gin.H{
			"arrived":  arrived,
			"distance": dist,
		},
	})
}
