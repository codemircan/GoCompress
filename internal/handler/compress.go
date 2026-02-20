package handler

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jules/image-comp-service/internal/service"
	"github.com/jules/image-comp-service/internal/utils"
)

type CompressHandler struct {
	imageService service.ImageService
}

func NewCompressHandler(imageService service.ImageService) *CompressHandler {
	return &CompressHandler{
		imageService: imageService,
	}
}

func (h *CompressHandler) Compress(c *gin.Context) {
	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "image field is required"})
		return
	}

	// 1. Open file to read header for validation
	srcFile, err := file.Open()
	if err != nil {
		slog.Error("failed to open uploaded file", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to process image"})
		return
	}
	defer srcFile.Close()

	// 2. Validate content type by sniffing first 512 bytes
	header := make([]byte, 512)
	n, err := srcFile.Read(header)
	if err != nil && err != io.EOF {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read image header"})
		return
	}

	if err := utils.ValidateImage(header[:n], file.Size); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Seek back to start after sniffing
	if seeker, ok := srcFile.(io.ReadSeeker); ok {
		seeker.Seek(0, io.SeekStart)
	} else {
		// This shouldn't happen with multipart files in Gin usually,
		// but let's be safe. If it's not a seeker, we'd need to buffer it.
		// multipart.File usually implements io.ReadSeeker.
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal processing error"})
		return
	}

	// 3. Parse query params
	quality, width, height := utils.ParseCompressionParams(c)
	if err := utils.CheckDimensions(width, height); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 4. Process image
	var buf bytes.Buffer
	opts := service.ImageOptions{
		Quality: quality,
		Width:   width,
		Height:  height,
	}

	// srcFile is a multipart.File which implements io.ReadSeeker
	if err := h.imageService.ProcessImage(c.Request.Context(), srcFile.(io.ReadSeeker), &buf, opts); err != nil {
		slog.Error("image processing failed", "error", err)
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": fmt.Sprintf("failed to process image: %v", err)})
		return
	}

	// 5. Return result
	c.Data(http.StatusOK, "image/webp", buf.Bytes())
}
