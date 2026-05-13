package httpx

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestParsePagination_Defaults(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/", nil)
	p := ParsePagination(c)
	if p.Page != 1 || p.Limit != 20 {
		t.Errorf("got %+v, want page=1 limit=20", p)
	}
}

func TestParsePagination_CapsLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/?page=3&limit=500", nil)
	p := ParsePagination(c)
	if p.Page != 3 || p.Limit != 100 {
		t.Errorf("got %+v, want page=3 limit=100", p)
	}
}

func TestParsePagination_Offset(t *testing.T) {
	p := Pagination{Page: 3, Limit: 20}
	if p.Offset() != 40 {
		t.Errorf("Offset() = %d, want 40", p.Offset())
	}
}
