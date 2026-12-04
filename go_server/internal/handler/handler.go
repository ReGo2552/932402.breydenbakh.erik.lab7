package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go_server/internal/model"
	"go_server/web"
)

const maxBodyBytes = 1 << 20 // 1 MiB

type Storage interface {
	GetProducts(ctx context.Context, filter model.ProductFilter) ([]model.Product, error)
	CreateProduct(ctx context.Context, name string, price float64, stock int) (model.Product, error)
	UpdateProductStock(ctx context.Context, id int64, stock int) (model.Product, error)
	DeleteProduct(ctx context.Context, id int64) error
}

type Handler struct {
	storage Storage
	log     *slog.Logger
}

func New(storage Storage, log *slog.Logger) *Handler {
	if log == nil {
		log = slog.Default()
	}
	return &Handler{
		storage: storage,
		log:     log,
	}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/products", h.getProducts)
	mux.HandleFunc("POST /api/products", h.createProduct)
	mux.HandleFunc("PATCH /api/products/{id}", h.updateProductStock)
	mux.HandleFunc("DELETE /api/products/{id}", h.deleteProduct)
	mux.Handle("GET /", http.FileServerFS(web.Assets))

	return h.recoverMiddleware(h.loggingMiddleware(mux))
}

func (h *Handler) getProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	minPrice, err := parseOptionalNonNegFloat(q, "minPrice")
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "minPrice must be a non-negative number")
		return
	}

	maxPrice, err := parseOptionalNonNegFloat(q, "maxPrice")
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "maxPrice must be a non-negative number")
		return
	}

	if minPrice != nil && maxPrice != nil && *minPrice > *maxPrice {
		h.writeError(w, http.StatusBadRequest, "minPrice must be less than or equal to maxPrice")
		return
	}

	products, err := h.storage.GetProducts(r.Context(), model.ProductFilter{
		MinPrice: minPrice,
		MaxPrice: maxPrice,
	})
	if err != nil {
		h.log.Error("failed to get products", "err", err)
		h.writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.writeJSON(w, http.StatusOK, products)
}

func (h *Handler) createProduct(w http.ResponseWriter, r *http.Request) {
	var req model.CreateProductRequest
	if err := decodeJSON(w, r, &req); err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if req.Name == nil || strings.TrimSpace(*req.Name) == "" {
		h.writeError(w, http.StatusBadRequest, "name must be a non-empty string")
		return
	}
	if req.Price == nil || math.IsNaN(*req.Price) || math.IsInf(*req.Price, 0) || *req.Price < 0 {
		h.writeError(w, http.StatusBadRequest, "price must be a non-negative number")
		return
	}
	if req.Stock == nil || *req.Stock < 0 {
		h.writeError(w, http.StatusBadRequest, "stock must be a non-negative integer")
		return
	}

	product, err := h.storage.CreateProduct(r.Context(), strings.TrimSpace(*req.Name), *req.Price, *req.Stock)
	if err != nil {
		h.log.Error("failed to create product", "err", err)
		h.writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.writeJSON(w, http.StatusCreated, product)
}

func (h *Handler) updateProductStock(w http.ResponseWriter, r *http.Request) {
	id, err := parsePositiveID(r.PathValue("id"))
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "id must be a positive integer")
		return
	}

	var req model.UpdateStockRequest
	if err := decodeJSON(w, r, &req); err != nil {
		if strings.HasPrefix(err.Error(), "json: unknown field ") {
			h.writeError(w, http.StatusBadRequest, "only stock can be updated")
			return
		}
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if req.Stock == nil || *req.Stock < 0 {
		h.writeError(w, http.StatusBadRequest, "stock must be a non-negative integer")
		return
	}

	product, err := h.storage.UpdateProductStock(r.Context(), id, *req.Stock)
	if errors.Is(err, model.ErrNotFound) {
		h.writeError(w, http.StatusNotFound, "product not found")
		return
	}
	if err != nil {
		h.log.Error("failed to update product stock", "id", id, "err", err)
		h.writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	h.writeJSON(w, http.StatusOK, product)
}

func (h *Handler) deleteProduct(w http.ResponseWriter, r *http.Request) {
	id, err := parsePositiveID(r.PathValue("id"))
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "id must be a positive integer")
		return
	}

	err = h.storage.DeleteProduct(r.Context(), id)
	if errors.Is(err, model.ErrNotFound) {
		h.writeError(w, http.StatusNotFound, "product not found")
		return
	}
	if err != nil {
		h.log.Error("failed to delete product", "id", id, "err", err)
		h.writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.log.Error("failed to encode json response", "err", err)
	}
}

func (h *Handler) writeError(w http.ResponseWriter, status int, msg string) {
	h.writeJSON(w, status, model.ErrorResponse{Error: msg})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return errors.New("request body must not be empty")
		}
		return err
	}

	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain a single JSON object")
	}

	return nil
}

func parsePositiveID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid id")
	}
	return id, nil
}

func parseOptionalNonNegFloat(q url.Values, key string) (*float64, error) {
	if !q.Has(key) {
		return nil, nil
	}

	raw := strings.TrimSpace(q.Get(key))
	if raw == "" {
		return nil, errors.New("empty value")
	}

	val, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(val) || math.IsInf(val, 0) || val < 0 {
		return nil, errors.New("invalid float")
	}

	return &val, nil
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

func (h *Handler) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		h.log.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration", time.Since(start).String(),
		)
	})
}

func (h *Handler) recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				h.log.Error("panic recovered", "panic", rec)
				h.writeError(w, http.StatusInternalServerError, "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
