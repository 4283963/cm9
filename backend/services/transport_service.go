package services

import (
	"cm9-backend/database"
	"cm9-backend/models"
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
)

type TransportService struct{}

type VehicleInput struct {
	PlateNumber string
	DriverName  string
	GpsDeviceID string
}

func NewTransportService() *TransportService {
	return &TransportService{}
}

func (ts *TransportService) CreateVehicleFromInput(input *VehicleInput) error {
	vehicle := &models.TransportVehicle{
		PlateNumber: input.PlateNumber,
		DriverName:  input.DriverName,
		GpsDeviceID: input.GpsDeviceID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Status:      "待命",
	}
	return database.DB.Create(vehicle).Error
}

func (ts *TransportService) GetVehicles() ([]models.TransportVehicle, error) {
	var vehicles []models.TransportVehicle
	err := database.DB.Order("created_at DESC").Find(&vehicles).Error
	return vehicles, err
}

func (ts *TransportService) GetVehicleByID(id string) (*models.TransportVehicle, error) {
	var vehicle models.TransportVehicle
	if err := database.DB.Where("id = ?", id).First(&vehicle).Error; err != nil {
		return nil, err
	}
	return &vehicle, nil
}

func (ts *TransportService) CreateVehicle(vehicle *models.TransportVehicle) error {
	vehicle.CreatedAt = time.Now()
	vehicle.UpdatedAt = time.Now()
	vehicle.Status = "待命"
	return database.DB.Create(vehicle).Error
}

func (ts *TransportService) ReportGps(vehicleID string, lat, lng, speed, heading float64) (*models.GpsTrack, error) {
	vid, err := uuid.Parse(vehicleID)
	if err != nil {
		return nil, errors.New("无效的运钞车ID")
	}

	track := &models.GpsTrack{
		VehicleID:  vid,
		Latitude:   lat,
		Longitude:  lng,
		Speed:      speed,
		Heading:    heading,
		RecordedAt: time.Now(),
		CreatedAt:  time.Now(),
	}

	if err := database.DB.Create(track).Error; err != nil {
		return nil, err
	}

	database.DB.Model(&models.TransportVehicle{}).
		Where("id = ?", vehicleID).
		Updates(map[string]interface{}{
			"current_lat": lat,
			"current_lng": lng,
			"last_report": time.Now(),
			"updated_at":  time.Now(),
		})

	return track, nil
}

func (ts *TransportService) GetGpsTracks(vehicleID string, since time.Time) ([]models.GpsTrack, error) {
	var tracks []models.GpsTrack
	query := database.DB.Where("vehicle_id = ?", vehicleID)
	if !since.IsZero() {
		query = query.Where("recorded_at > ?", since)
	}
	err := query.Order("recorded_at ASC").Limit(500).Find(&tracks).Error
	return tracks, err
}

func (ts *TransportService) DispatchVehicle(vehicleID, allocationID string) error {
	vid, err := uuid.Parse(vehicleID)
	if err != nil {
		return errors.New("无效的运钞车ID")
	}
	aid, err := uuid.Parse(allocationID)
	if err != nil {
		return errors.New("无效的调拨单ID")
	}

	err = database.DB.Model(&models.TransportVehicle{}).
		Where("id = ?", vid).
		Updates(map[string]interface{}{
			"status":     "运输中",
			"updated_at": time.Now(),
		}).Error
	if err != nil {
		return err
	}

	return database.DB.Model(&models.Allocation{}).
		Where("id = ?", aid).
		Updates(map[string]interface{}{
			"vehicle_id":          vid,
			"verification_status": "待验证",
			"status":              "在途",
			"updated_at":          time.Now(),
		}).Error
}

func (ts *TransportService) MarkArrived(vehicleID string) error {
	return database.DB.Model(&models.TransportVehicle{}).
		Where("id = ?", vehicleID).
		Updates(map[string]interface{}{
			"status":     "已到达",
			"updated_at": time.Now(),
		}).Error
}

func (ts *TransportService) CheckArrival(vehicleID string, branchLat, branchLng float64, radiusKm float64) (bool, float64) {
	var vehicle models.TransportVehicle
	if err := database.DB.Where("id = ?", vehicleID).First(&vehicle).Error; err != nil {
		return false, -1
	}

	dist := haversine(vehicle.CurrentLat, vehicle.CurrentLng, branchLat, branchLng)
	return dist <= radiusKm, dist
}

func haversine(lat1, lng1, lat2, lng2 float64) float64 {
	const R = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLng := (lng2 - lng1) * math.Pi / 180.0
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}
