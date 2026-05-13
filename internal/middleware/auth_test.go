package middleware

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/dapjw/taskmanager/internal/auth"
)

func TestAuthRequired_RejectsMissingHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jm := auth.NewJWTManager("this-is-a-32-byte-secret-key-1234", time.Hour)
	r := gin.New()
	r.Use(AuthRequired(jm))
	r.GET("/", func(c *gin.Context) { c.Status(200) })

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 401 {
		t.Errorf("status = %d, want 401", w.Code)
	}
}

func TestAuthRequired_RejectsBadToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jm := auth.NewJWTManager("this-is-a-32-byte-secret-key-1234", time.Hour)
	r := gin.New()
	r.Use(AuthRequired(jm))
	r.GET("/", func(c *gin.Context) { c.Status(200) })

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer not-a-token")
	r.ServeHTTP(w, req)
	if w.Code != 401 {
		t.Errorf("status = %d, want 401", w.Code)
	}
}

func TestAuthRequired_AcceptsValidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jm := auth.NewJWTManager("this-is-a-32-byte-secret-key-1234", time.Hour)
	uid := uuid.New()
	tok, _ := jm.Generate(uid, "x@y.com")

	r := gin.New()
	r.Use(AuthRequired(jm))
	var capturedID uuid.UUID
	r.GET("/", func(c *gin.Context) {
		v, _ := c.Get(UserIDKey)
		capturedID, _ = v.(uuid.UUID)
		c.Status(200)
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Errorf("status = %d, want 200", w.Code)
	}
	if capturedID != uid {
		t.Errorf("user id = %v, want %v", capturedID, uid)
	}
}
