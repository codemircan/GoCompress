package utils

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	DefaultQuality = 75
	MinQuality     = 1
	MaxQuality     = 100
)

// ParseCompressionParams extracts quality, width, and height from query parameters
func ParseCompressionParams(c *gin.Context) (quality, width, height int) {
	qualityStr := c.DefaultQuery("quality", strconv.Itoa(DefaultQuality))
	widthStr := c.Query("width")
	heightStr := c.Query("height")

	quality, err := strconv.Atoi(qualityStr)
	if err != nil || quality < MinQuality || quality > MaxQuality {
		quality = DefaultQuality
	}

	width, _ = strconv.Atoi(widthStr)
	height, _ = strconv.Atoi(heightStr)

	return quality, width, height
}
