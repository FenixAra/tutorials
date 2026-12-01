package routes

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"example.com/shop/internal/daos"
	"example.com/shop/internal/database"
	"example.com/shop/internal/handlers"
	"example.com/shop/internal/services"
	"github.com/gin-gonic/gin"
)

// newTestRouter wires the real layers on a fresh SQLite file in a temp dir.
func newTestRouter(t *testing.T) *gin.Engine {
	gin.SetMode(gin.TestMode)
	db, err := database.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	svc := services.NewProductService(daos.NewProductDAO(db))
	return New(handlers.NewProductHandler(svc))
}

func do(r http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestProductsAPI(t *testing.T) {
	r := newTestRouter(t)
	tests := []struct {
		method, path, body string
		want               int
	}{
		{"POST", "/products", `{"name":"Masala chai","price_paise":4900}`, 201},
		{"POST", "/products", `{"name":"Masala chai","price_paise":4900}`, 409},
		{"POST", "/products", `{"name":"Free lunch","price_paise":0}`, 400},
		{"GET", "/products/1", "", 200},
		{"GET", "/products/42", "", 404},
		{"GET", "/products/abc", "", 400},
		{"DELETE", "/products/1", "", 204},
		{"GET", "/products/1", "", 404},
	}
	for _, tt := range tests {
		w := do(r, tt.method, tt.path, tt.body)
		if w.Code != tt.want {
			t.Errorf("%s %s: status %d, want %d (body %s)", tt.method, tt.path, w.Code, tt.want, w.Body)
		}
	}
}
