package utils

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestParseCompressionParams(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name        string
		queryString string
		wantQual    int
		wantWidth   int
		wantHeight  int
	}{
		{"Default values", "", 75, 0, 0},
		{"Custom quality", "?quality=90", 90, 0, 0},
		{"Custom dimensions", "?width=100&height=200", 75, 100, 200},
		{"Invalid quality low", "?quality=0", 75, 0, 0},
		{"Invalid quality high", "?quality=101", 75, 0, 0},
		{"Non-numeric quality", "?quality=abc", 75, 0, 0},
		{"Non-numeric dimensions", "?width=abc&height=def", 75, 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest("POST", "/"+tt.queryString, nil)

			q, w, h := ParseCompressionParams(c)
			if q != tt.wantQual || w != tt.wantWidth || h != tt.wantHeight {
				t.Errorf("ParseCompressionParams() = (%v, %v, %v), want (%v, %v, %v)", q, w, h, tt.wantQual, tt.wantWidth, tt.wantHeight)
			}
		})
	}
}
