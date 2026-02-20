package utils

import (
	"testing"
)

func TestValidateImage(t *testing.T) {
	// Real headers for http.DetectContentType
	jpegHeader := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 0x4A, 0x46, 0x49, 0x46}
	pngHeader := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}
	webpHeader := []byte("RIFF\x00\x00\x00\x00WEBPVP8 ")
	gifHeader := []byte("GIF89a")

	tests := []struct {
		name    string
		data    []byte
		size    int64
		wantErr bool
	}{
		{"Valid JPEG", jpegHeader, 5 * 1024 * 1024, false},
		{"Valid PNG", pngHeader, 1 * 1024 * 1024, false},
		{"Valid WebP", webpHeader, 10 * 1024 * 1024, false},
		{"Too large", jpegHeader, 11 * 1024 * 1024, true},
		{"Unsupported type (GIF)", gifHeader, 1 * 1024 * 1024, true},
		{"Invalid type", []byte("not an image"), 1 * 1024 * 1024, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateImage(tt.data, tt.size); (err != nil) != tt.wantErr {
				t.Errorf("ValidateImage() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCheckDimensions(t *testing.T) {
	tests := []struct {
		name    string
		width   int
		height  int
		wantErr bool
	}{
		{"Valid dimensions", 1024, 768, false},
		{"Max dimensions", 8192, 8192, false},
		{"Too wide", 8193, 100, true},
		{"Too high", 100, 8193, true},
		{"Negative width", -1, 100, true},
		{"Negative height", 100, -1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := CheckDimensions(tt.width, tt.height); (err != nil) != tt.wantErr {
				t.Errorf("CheckDimensions() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
