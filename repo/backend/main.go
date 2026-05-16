package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yuwangi/daemon-manager/internal/manager"
	"github.com/yuwangi/daemon-manager/internal/models"
	"github.com/yuwangi/daemon-manager/internal/scheduler"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var (
	db *gorm.DB
	pm *manager.ProcessManager
	sc *scheduler.Scheduler
)

func main() {
	var err error
	db, err = gorm.Open(sqlite.Open("daemon.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database")
	}

	db.AutoMigrate(&models.ProcessConfig{})

	pm = manager.NewProcessManager()
	pm.OnExit = func(id uint, err error) {
		log.Printf("Process %d exited, updating status in DB", id)
		db.Model(&models.ProcessConfig{}).Where("id = ?", id).Update("status", "stopped")
	}
	sc = scheduler.NewScheduler(db, pm)
	sc.Start()
	sc.ReloadAll()

	r := gin.Default()

	// CORS
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	api := r.Group("/api")
	{
		api.GET("/processes", getProcesses)
		api.POST("/processes", createProcess)
		api.PUT("/processes/:id", updateProcess)
		api.DELETE("/processes/:id", deleteProcess)
		api.POST("/processes/:id/start", startProcess)
		api.POST("/processes/:id/stop", stopProcess)
	}

	r.Run(":8207") // Using 8207 as per user_rule recommendation for 3305 project
}

func getProcesses(c *gin.Context) {
	var processes []models.ProcessConfig
	db.Find(&processes)

	// Update status from manager memory for accurate real-time status
	for i := range processes {
		processes[i].Status = pm.GetStatus(processes[i].ID)
	}

	c.JSON(http.StatusOK, processes)
}

func createProcess(c *gin.Context) {
	var config models.ProcessConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		log.Printf("Binding error: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	log.Printf("Successfully bound config: %+v", config)

	if err := db.Create(&config).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	sc.UpdateSchedule(&config)
	c.JSON(http.StatusOK, config)
}

func updateProcess(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var config models.ProcessConfig
	if err := db.First(&config, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Process not found"})
		return
	}

	if err := c.ShouldBindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db.Save(&config)
	sc.UpdateSchedule(&config)
	c.JSON(http.StatusOK, config)
}

func deleteProcess(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	pm.StopProcess(uint(id))
	sc.RemoveSchedule(uint(id))
	db.Delete(&models.ProcessConfig{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "Process deleted"})
}

func startProcess(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var config models.ProcessConfig
	if err := db.First(&config, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Process not found"})
		return
	}

	if err := pm.StartProcess(&config); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "running"})
}

func stopProcess(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := pm.StopProcess(uint(id)); err != nil {
		// If process not running in manager, check if it's already stopped in DB
		var config models.ProcessConfig
		if dbErr := db.First(&config, id).Error; dbErr == nil {
			if config.Status == "stopped" {
				c.JSON(http.StatusOK, gin.H{"status": "stopped", "message": "process already stopped"})
				return
			}
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "stopped"})
}
