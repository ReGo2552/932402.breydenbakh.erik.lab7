package handler_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go_server/internal/handler"
	"go_server/internal/model"
	"go_server/internal/repository"
)

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()

	repo, err := repository.NewSQLite(":memory:")
	if err != nil {
		t.Fatalf("NewSQLite(:memory:): %v", err)
	}
	t.Cleanup(func() { _ = repo.Close() })

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return handler.New(repo, logger).Routes()
}

func doReq(t *testing.T, h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()

	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, target, r)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestProductsCRUDAndPriceFilter(t *testing.T) {
	h := newTestHandler(t)

	// Empty list returns [] rather than null.
	rec := doReq(t, h, http.MethodGet, "/api/products", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET empty status = %d, want 200", rec.Code)
	}
	if strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Fatalf("GET empty body = %q, want []", rec.Body.String())
	}

	// Root serves embedded HTML page.
	pageRec := doReq(t, h, http.MethodGet, "/", "")
	if pageRec.Code != http.StatusOK || !strings.Contains(pageRec.Body.String(), "<!DOCTYPE html>") {
		t.Fatalf("GET / status = %d, expected HTML document", pageRec.Code)
	}

	// Create 3 products.
	inputs := []string{
		`{"name":"  Мышь  ","price":500,"stock":15}`,
		`{"name":"Клавиатура","price":1500,"stock":10}`,
		`{"name":"Монитор","price":25000,"stock":3}`,
	}
	for _, in := range inputs {
		rec = doReq(t, h, http.MethodPost, "/api/products", in)
		if rec.Code != http.StatusCreated {
			t.Fatalf("POST %s status = %d, body = %s", in, rec.Code, rec.Body.String())
		}
	}

	// Filter with both minPrice and maxPrice (BETWEEN).
	rec = doReq(t, h, http.MethodGet, "/api/products?minPrice=500&maxPrice=2000", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET filtered status = %d", rec.Code)
	}
	var filtered []model.Product
	if err := json.Unmarshal(rec.Body.Bytes(), &filtered); err != nil {
		t.Fatalf("unmarshal filtered: %v", err)
	}
	if len(filtered) != 2 || filtered[0].Name != "Мышь" || filtered[1].Name != "Клавиатура" {
		t.Fatalf("unexpected filtered products: %+v", filtered)
	}

	// PATCH stock only.
	rec = doReq(t, h, http.MethodPatch, "/api/products/2", `{"stock":42}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var updated model.Product
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil {
		t.Fatalf("unmarshal updated: %v", err)
	}
	if updated.ID != 2 || updated.Stock != 42 || updated.Name != "Клавиатура" || updated.Price != 1500 {
		t.Fatalf("unexpected updated product: %+v", updated)
	}

	// DELETE existing product.
	rec = doReq(t, h, http.MethodDelete, "/api/products/2", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE status = %d, want 204", rec.Code)
	}

	// DELETE already deleted -> 404.
	rec = doReq(t, h, http.MethodDelete, "/api/products/2", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("DELETE missing status = %d, want 404", rec.Code)
	}

	// PATCH missing -> 404.
	rec = doReq(t, h, http.MethodPatch, "/api/products/999", `{"stock":1}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("PATCH missing status = %d, want 404", rec.Code)
	}
}

func TestValidationErrors(t *testing.T) {
	h := newTestHandler(t)

	// Seed one valid product for PATCH tests.
	rec := doReq(t, h, http.MethodPost, "/api/products", `{"name":"Item","price":100,"stock":5}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("seed POST failed: %d", rec.Code)
	}

	cases := []struct {
		name   string
		method string
		target string
		body   string
	}{
		{"negative minPrice", http.MethodGet, "/api/products?minPrice=-1", ""},
		{"NaN minPrice", http.MethodGet, "/api/products?minPrice=NaN", ""},
		{"Inf maxPrice", http.MethodGet, "/api/products?maxPrice=Inf", ""},
		{"empty minPrice", http.MethodGet, "/api/products?minPrice=", ""},
		{"minPrice > maxPrice", http.MethodGet, "/api/products?minPrice=500&maxPrice=100", ""},

		{"POST empty body", http.MethodPost, "/api/products", ""},
		{"POST blank name", http.MethodPost, "/api/products", `{"name":"   ","price":10,"stock":1}`},
		{"POST missing price", http.MethodPost, "/api/products", `{"name":"A","stock":1}`},
		{"POST negative price", http.MethodPost, "/api/products", `{"name":"A","price":-5,"stock":1}`},
		{"POST negative stock", http.MethodPost, "/api/products", `{"name":"A","price":5,"stock":-1}`},
		{"POST float stock", http.MethodPost, "/api/products", `{"name":"A","price":5,"stock":1.5}`},
		{"POST unknown field", http.MethodPost, "/api/products", `{"name":"A","price":5,"stock":1,"extra":true}`},

		{"PATCH invalid id", http.MethodPatch, "/api/products/abc", `{"stock":1}`},
		{"PATCH zero id", http.MethodPatch, "/api/products/0", `{"stock":1}`},
		{"PATCH extra field", http.MethodPatch, "/api/products/1", `{"stock":1,"price":999}`},
		{"PATCH only price", http.MethodPatch, "/api/products/1", `{"price":999}`},
		{"PATCH negative stock", http.MethodPatch, "/api/products/1", `{"stock":-2}`},
		{"PATCH float stock", http.MethodPatch, "/api/products/1", `{"stock":2.5}`},
		{"PATCH null stock", http.MethodPatch, "/api/products/1", `{"stock":null}`},
		{"PATCH empty object", http.MethodPatch, "/api/products/1", `{}`},

		{"DELETE invalid id", http.MethodDelete, "/api/products/-5", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := doReq(t, h, tc.method, tc.target, tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("%s: status = %d, want 400 (body: %s)", tc.name, rec.Code, rec.Body.String())
			}
		})
	}
}
