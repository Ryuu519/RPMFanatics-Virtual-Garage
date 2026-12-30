package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Ryuu519/RPMFanatics-Virtual-Garage/internal/token"
)

func newTestRouter(tokens *token.Manager) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	ok := func(c *gin.Context) { c.Status(http.StatusOK) }

	r.GET("/protected", AuthRequired(tokens), ok)
	r.GET("/admin", AuthRequired(tokens), RequireRole("admin"), ok)

	return r
}

func statusFor(r *gin.Engine, path, authHeader string) int {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Code
}

func TestAuthMiddleware(t *testing.T) {
	tokens := token.NewManager("a-test-secret-that-is-long-enough-1234567890", time.Hour)
	r := newTestRouter(tokens)

	memberToken, _ := tokens.Generate(1, "member")
	adminToken, _ := tokens.Generate(2, "admin")

	tests := []struct {
		name   string
		path   string
		header string
		want   int
	}{
		{"no header", "/protected", "", http.StatusUnauthorized},
		{"header without Bearer prefix", "/protected", memberToken, http.StatusUnauthorized},
		{"fake token", "/protected", "Bearer abc", http.StatusUnauthorized},
		{"valid member token", "/protected", "Bearer " + memberToken, http.StatusOK},
		{"member on admin route", "/admin", "Bearer " + memberToken, http.StatusForbidden},
		{"admin on admin route", "/admin", "Bearer " + adminToken, http.StatusOK},
		{"no token on admin route", "/admin", "", http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := statusFor(r, tt.path, tt.header); got != tt.want {
				t.Errorf("status = %d, want %d", got, tt.want)
			}
		})
	}
}
