package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ponchik327/SalesTracker/internal/domain"
	"github.com/ponchik327/SalesTracker/internal/handler"
	mockhdl "github.com/ponchik327/SalesTracker/mocks/handler"
)

func newRouter(h *handler.Handler) http.Handler {
	r := chi.NewRouter()
	r.Get("/items", h.ListItems)
	r.Post("/items", h.CreateItem)
	r.Get("/items/{id}", h.GetItem)
	r.Put("/items/{id}", h.UpdateItem)
	r.Delete("/items/{id}", h.DeleteItem)
	r.Get("/items/export.csv", h.ExportCSV)
	r.Get("/analytics", h.Analytics)
	return r
}

func TestCreateItem(t *testing.T) {
	t.Parallel()
	svc := mockhdl.NewItemService(t)
	stats := mockhdl.NewAnalyticsService(t)
	now := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	svc.EXPECT().Create(mock.Anything, mock.MatchedBy(func(i *domain.Item) bool {
		return i.Type == domain.ItemIncome && i.Amount == 50 && i.Category == "c" && i.Date.Equal(now)
	})).Return(&domain.Item{ID: 1, Type: domain.ItemIncome, Amount: 50, Category: "c", Date: now}, nil)

	h := handler.New(svc, stats)
	body := `{"type":"income","amount":50,"category":"c","date":"2025-01-02T03:04:05Z"}`
	req := httptest.NewRequest(http.MethodPost, "/items", strings.NewReader(body))
	w := httptest.NewRecorder()
	newRouter(h).ServeHTTP(w, req)
	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestUpdateItem_NotFound(t *testing.T) {
	t.Parallel()
	svc := mockhdl.NewItemService(t)
	stats := mockhdl.NewAnalyticsService(t)
	svc.EXPECT().Update(mock.Anything, mock.Anything).Return(nil, domain.ErrNotFound)

	h := handler.New(svc, stats)
	body := `{"type":"income","amount":5,"category":"c","date":"2025-01-02T00:00:00Z"}`
	req := httptest.NewRequest(http.MethodPut, "/items/99", strings.NewReader(body))
	w := httptest.NewRecorder()
	newRouter(h).ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestDeleteItem(t *testing.T) {
	t.Parallel()
	svc := mockhdl.NewItemService(t)
	stats := mockhdl.NewAnalyticsService(t)
	svc.EXPECT().Delete(mock.Anything, int64(7)).Return(nil)

	h := handler.New(svc, stats)
	req := httptest.NewRequest(http.MethodDelete, "/items/7", nil)
	w := httptest.NewRecorder()
	newRouter(h).ServeHTTP(w, req)
	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestListItems_BadType(t *testing.T) {
	t.Parallel()
	svc := mockhdl.NewItemService(t)
	stats := mockhdl.NewAnalyticsService(t)
	h := handler.New(svc, stats)
	req := httptest.NewRequest(http.MethodGet, "/items?type=lol", nil)
	w := httptest.NewRecorder()
	newRouter(h).ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestAnalytics_OK(t *testing.T) {
	t.Parallel()
	svc := mockhdl.NewItemService(t)
	stats := mockhdl.NewAnalyticsService(t)
	stats.EXPECT().Analytics(mock.Anything, mock.Anything).
		Return(domain.Analytics{Count: 2, Sum: 30, Avg: 15, Median: 15, P90: 20}, nil)

	h := handler.New(svc, stats)
	req := httptest.NewRequest(http.MethodGet, "/analytics?from=2025-01-01&to=2025-12-31", nil)
	w := httptest.NewRecorder()
	newRouter(h).ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	var got domain.Analytics
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	assert.Equal(t, int64(2), got.Count)
	assert.InDelta(t, 15.0, got.Avg, 0.0001)
}

func TestCreateItem_BadJSON(t *testing.T) {
	t.Parallel()
	svc := mockhdl.NewItemService(t)
	stats := mockhdl.NewAnalyticsService(t)
	h := handler.New(svc, stats)
	req := httptest.NewRequest(http.MethodPost, "/items", bytes.NewReader([]byte("{")))
	w := httptest.NewRecorder()
	newRouter(h).ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	body, _ := io.ReadAll(w.Body)
	assert.Contains(t, string(body), "decode body")
}

var _ = context.Background
