package service

import (
	"context"
	"fmt"
	"image"
	"io"

	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	"github.com/chai2010/webp"
	"github.com/disintegration/imaging"
	"github.com/jules/image-comp-service/pkg/constants"
)

// ImageOptions defines the compression and resizing parameters
type ImageOptions struct {
	Quality int
	Width   int
	Height  int
}

// ImageService defines the interface for image processing
type ImageService interface {
	ProcessImage(ctx context.Context, r io.ReadSeeker, w io.Writer, opts ImageOptions) error
}

type imageService struct{}

// NewImageService creates a new instance of ImageService
func NewImageService() ImageService {
	return &imageService{}
}

// ProcessImage decodes an image from r, resizes it if needed, and encodes it as WebP to w
func (s *imageService) ProcessImage(ctx context.Context, r io.ReadSeeker, w io.Writer, opts ImageOptions) error {
	// 1. Check dimensions first (Image Bomb protection)
	config, format, err := image.DecodeConfig(r)
	if err != nil {
		return fmt.Errorf("failed to decode image config: %w", err)
	}

	if config.Width > constants.MaxDimension || config.Height > constants.MaxDimension {
		return fmt.Errorf("image dimensions %dx%d exceed maximum limit of %d", config.Width, config.Height, constants.MaxDimension)
	}

	// Seek back to start for full decode
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("failed to seek to start of image: %w", err)
	}

	// 2. Decode image
	// Check context before heavy processing
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	img, _, err := image.Decode(r)
	if err != nil {
		return fmt.Errorf("failed to decode image: %w", err)
	}

	// 3. Resize if requested
	if opts.Width > 0 || opts.Height > 0 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		img = imaging.Resize(img, opts.Width, opts.Height, imaging.Lanczos)
	}

	// 4. Encode to WebP
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	err = webp.Encode(w, img, &webp.Options{
		Lossless: false,
		Quality:  float32(opts.Quality),
	})
	if err != nil {
		return fmt.Errorf("failed to encode image to webp (original format: %s): %w", format, err)
	}

	return nil
}
