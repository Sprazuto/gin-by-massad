package controllers

import (
	"context"
	"net/http"
	"os"
	"time"

	"aset-app/db"
	"aset-app/helpers"

	"github.com/gin-gonic/gin"
)

type AppController struct{}

// Version returns the current version of the app from environment variable
func (a *AppController) Version(c *gin.Context) {
	version := os.Getenv("API_VERSION")
	if version == "" {
		version = "unknown"
	}
	c.JSON(http.StatusOK, gin.H{
		"version": version,
		"patch":   "1.0.4.8",
	})
}

// Health reports the liveness/readiness of the app and its dependencies
// (PostgreSQL and Redis). Returns 200 when all checks pass, 503 otherwise.
func (a *AppController) Health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	checks := gin.H{}
	healthy := true

	dbMap := db.GetDB()
	if dbMap == nil {
		checks["postgres"] = "down: not initialized"
		healthy = false
	} else if err := dbMap.Db.PingContext(ctx); err != nil {
		checks["postgres"] = "down: " + err.Error()
		healthy = false
	} else {
		checks["postgres"] = "up"
	}

	redisClient := db.GetRedis()
	if redisClient == nil {
		checks["redis"] = "down: not initialized"
		healthy = false
	} else if err := redisClient.Ping().Err(); err != nil {
		checks["redis"] = "down: " + err.Error()
		healthy = false
	} else {
		checks["redis"] = "up"
	}

	status := http.StatusOK
	statusText := "ok"
	if !healthy {
		status = http.StatusServiceUnavailable
		statusText = "unhealthy"
	}

	c.JSON(status, gin.H{
		"status":    statusText,
		"version":   os.Getenv("API_VERSION"),
		"checks":    checks,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

// ErrorLogs returns recent error logs from Redis for debugging
func (a *AppController) ErrorLogs(c *gin.Context) {
	entries, err := helpers.GetRecentErrors()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get error logs"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"error_logs": entries})
}
