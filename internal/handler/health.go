package handler

import (
	"net/http"
	"runtime"

	"github.com/gin-gonic/gin"
)

func HealthCheck(c *gin.Context) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"metrics": gin.H{
			"goroutines": runtime.NumGoroutine(),
			"alloc_mb":   m.Alloc / 1024 / 1024,
			"sys_mb":     m.Sys / 1024 / 1024,
		},
	})
}
