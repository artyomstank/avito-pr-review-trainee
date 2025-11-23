package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func (h *Handler) GetStats(c *gin.Context) {
	start := time.Now()
	ctx := c.Request.Context()

	stats, err := h.svc.GetStats(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": gin.H{
				"code":    "STATS_ERROR",
				"message": "Failed to retrieve statistics",
			},
		})
		return
	}

	duration := time.Since(start).Seconds()

	c.JSON(http.StatusOK, gin.H{
		"data":      stats,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"duration":  duration,
	})
}
