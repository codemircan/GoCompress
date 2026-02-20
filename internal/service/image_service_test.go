package service

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/chai2010/webp"
)

func TestImageService_ProcessImage(t *testing.T) {
	s := NewImageService()

	// Create a simple 100x100 PNG image
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	for x := 0; x < 100; x++ {
		for y := 0; y < 100; y++ {
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), 255, 255})
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("failed to encode dummy image: %v", err)
	}

	tests := []struct {
		name      string
		opts      ImageOptions
		wantErr   bool
		checkSize bool
		wantW     int
		wantH     int
	}{
		{
			name: "Basic compression",
			opts: ImageOptions{Quality: 75},
		},
		{
			name: "Resize width only",
			opts: ImageOptions{Quality: 75, Width: 50},
			checkSize: true,
			wantW: 50,
			wantH: 50, // Aspect ratio 1:1
		},
		{
			name: "Resize height only",
			opts: ImageOptions{Quality: 75, Height: 25},
			checkSize: true,
			wantW: 25,
			wantH: 25, // Aspect ratio 1:1
		},
		{
			name: "Resize both",
			opts: ImageOptions{Quality: 75, Width: 30, Height: 40},
			checkSize: true,
			wantW: 30,
			wantH: 40,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := bytes.NewReader(buf.Bytes())
			var output bytes.Buffer

			err := s.ProcessImage(context.Background(), input, &output, tt.opts)
			if (err != nil) != tt.wantErr {
				t.Errorf("ProcessImage() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				// Verify it's a valid WebP
				decoded, err := webp.Decode(&output)
				if err != nil {
					t.Errorf("failed to decode output webp: %v", err)
					return
				}

				if tt.checkSize {
					bounds := decoded.Bounds()
					if bounds.Dx() != tt.wantW || bounds.Dy() != tt.wantH {
						t.Errorf("output dimensions = %dx%d, want %dx%d", bounds.Dx(), bounds.Dy(), tt.wantW, tt.wantH)
					}
				}
			}
		})
	}
}
