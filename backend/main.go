package main

import (
	"cm9-backend/config"
	"cm9-backend/database"
	"cm9-backend/handlers"
	"cm9-backend/middleware"
	"cm9-backend/models"
	"cm9-backend/seed"
	"cm9-backend/services"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func main() {
	cfg := config.Load()

	if err := database.Init(cfg); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	err := database.AutoMigrate(
		&models.Branch{},
		&models.CashPosition{},
		&models.VaultSensorData{},
		&models.VaultStatus{},
		&models.VaultBalanceLog{},
		&models.TransportVehicle{},
		&models.GpsTrack{},
		&models.DualAuthRecord{},
		&models.Allocation{},
		&models.Alert{},
	)
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	seed.InitSeedData()

	wsHub := middleware.NewWebSocketHub()
	go wsHub.Run()

	stateMachine := services.NewStateMachine()
	alertEngine := services.NewAlertEngine(stateMachine, wsHub)
	dualAuthSvc := services.NewDualAuthService()
	allocationSvc := services.NewAllocationService(stateMachine, alertEngine, dualAuthSvc)
	transportSvc := services.NewTransportService()

	branchHandler := handlers.NewBranchHandler()
	vaultHandler := handlers.NewVaultHandler(stateMachine, allocationSvc)
	allocationHandler := handlers.NewAllocationHandler(allocationSvc)
	dashboardHandler := handlers.NewDashboardHandler(allocationSvc, alertEngine)
	alertHandler := handlers.NewAlertHandler(alertEngine)
	transportHandler := handlers.NewTransportHandler(transportSvc)
	dualAuthHandler := handlers.NewDualAuthHandler(dualAuthSvc)

	r := gin.Default()
	r.Use(middleware.CORS())

	api := r.Group("/api")
	{
		branches := api.Group("/branches")
		{
			branches.GET("", branchHandler.GetBranches)
			branches.GET("/:id", branchHandler.GetBranchByID)
			branches.POST("/position", branchHandler.ReportCashPosition)
			branches.GET("/positions", branchHandler.GetBranchPositions)
		}

		vault := api.Group("/vault")
		{
			vault.GET("/status", vaultHandler.GetVaultStatus)
			vault.PUT("/status", vaultHandler.UpdateVaultStatus)
			vault.POST("/sensor", vaultHandler.ReportSensorData)
			vault.GET("/sensor/history", vaultHandler.GetSensorHistory)
		}

		allocations := api.Group("/allocations")
		{
			allocations.GET("", allocationHandler.GetAllocations)
			allocations.POST("", allocationHandler.CreateAllocation)
			allocations.PUT("/:id/approve", allocationHandler.ApproveAllocation)
			allocations.PUT("/:id/complete", allocationHandler.CompleteAllocation)
			allocations.PUT("/:id/cancel", allocationHandler.CancelAllocation)
			allocations.GET("/net-demand", allocationHandler.GetNetDemand)
		}

		dashboard := api.Group("/dashboard")
		{
			dashboard.GET("/overview", dashboardHandler.GetOverview)
			dashboard.GET("/trends", dashboardHandler.GetTrends)
			dashboard.GET("/ranking", dashboardHandler.GetBranchRanking)
		}

		alerts := api.Group("/alerts")
		{
			alerts.GET("", alertHandler.GetAlerts)
			alerts.GET("/active", alertHandler.GetActiveAlerts)
			alerts.PUT("/:id/resolve", alertHandler.ResolveAlert)
		}

		transport := api.Group("/transport")
		{
			transport.GET("/vehicles", transportHandler.GetVehicles)
			transport.POST("/vehicles", transportHandler.CreateVehicle)
			transport.POST("/gps", transportHandler.ReportGps)
			transport.GET("/gps/:vehicleId", transportHandler.GetGpsTracks)
			transport.POST("/dispatch", transportHandler.DispatchVehicle)
			transport.PUT("/vehicles/:vehicleId/arrive", transportHandler.MarkArrived)
			transport.GET("/vehicles/:vehicleId/check-arrival", transportHandler.CheckArrival)
		}

		dualAuth := api.Group("/dual-auth")
		{
			dualAuth.POST("/init", dualAuthHandler.InitDualAuth)
			dualAuth.POST("/verify", dualAuthHandler.VerifyPerson)
			dualAuth.GET("/status/:allocationId", dualAuthHandler.GetDualAuthStatus)
		}
	}

	r.GET("/ws/alerts", func(c *gin.Context) {
		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			log.Printf("WebSocket upgrade error: %v", err)
			return
		}

		wsHub.RegisterClient(conn)

		defer func() {
			wsHub.UnregisterClient(conn)
			conn.Close()
		}()

		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				break
			}
		}
	})

	log.Printf("Server starting on port %s...", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
