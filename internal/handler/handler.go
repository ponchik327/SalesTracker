package handler

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/ponchik327/SalesTracker/internal/domain"
)

type ItemService interface {
	Create(ctx context.Context, item *domain.Item) (*domain.Item, error)
	Update(ctx context.Context, item *domain.Item) (*domain.Item, error)
	Delete(ctx context.Context, id int64) error
	Get(ctx context.Context, id int64) (*domain.Item, error)
	List(ctx context.Context, f domain.ItemFilter) ([]domain.Item, error)
}

type AnalyticsService interface {
	Analytics(ctx context.Context, f domain.AnalyticsFilter) (domain.Analytics, error)
}

type Handler struct {
	items ItemService
	stats AnalyticsService
}

func New(items ItemService, stats AnalyticsService) *Handler {
	return &Handler{items: items, stats: stats}
}

type itemRequest struct {
	Type        domain.ItemType `json:"type"`
	Amount      float64         `json:"amount"`
	Category    string          `json:"category"`
	Date        time.Time       `json:"date"`
	Description string          `json:"description"`
}

func (r itemRequest) toDomain(id int64) *domain.Item {
	return &domain.Item{
		ID:          id,
		Type:        r.Type,
		Amount:      r.Amount,
		Category:    r.Category,
		Date:        r.Date,
		Description: r.Description,
	}
}

func (h *Handler) CreateItem(w http.ResponseWriter, r *http.Request) {
	var req itemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode body: %w", err))
		return
	}
	out, err := h.items.Create(r.Context(), req.toDomain(0))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

func (h *Handler) UpdateItem(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req itemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("decode body: %w", err))
		return
	}
	out, err := h.items.Update(r.Context(), req.toDomain(id))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) DeleteItem(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := h.items.Delete(r.Context(), id); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetItem(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	out, err := h.items.Get(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) ListItems(w http.ResponseWriter, r *http.Request) {
	f, err := parseItemFilter(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	out, err := h.items.List(r.Context(), f)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) ExportCSV(w http.ResponseWriter, r *http.Request) {
	f, err := parseItemFilter(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	f.Limit = 0
	f.Offset = 0
	items, err := h.items.List(r.Context(), f)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="items.csv"`)
	cw := csv.NewWriter(w)
	defer cw.Flush()
	_ = cw.Write([]string{"id", "type", "amount", "category", "date", "description", "created_at", "updated_at"})
	for _, it := range items {
		_ = cw.Write([]string{
			strconv.FormatInt(it.ID, 10),
			string(it.Type),
			strconv.FormatFloat(it.Amount, 'f', -1, 64),
			it.Category,
			it.Date.Format(time.RFC3339),
			it.Description,
			it.CreatedAt.Format(time.RFC3339),
			it.UpdatedAt.Format(time.RFC3339),
		})
	}
}

func (h *Handler) Analytics(w http.ResponseWriter, r *http.Request) {
	f, err := parseAnalyticsFilter(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	out, err := h.stats.Analytics(r.Context(), f)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func parseID(r *http.Request) (int64, error) {
	raw := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid id %q", raw)
	}
	return id, nil
}

func parseItemFilter(r *http.Request) (domain.ItemFilter, error) {
	q := r.URL.Query()
	from, to, typ, category, err := parseCommonFilter(q)
	if err != nil {
		return domain.ItemFilter{}, err
	}
	f := domain.ItemFilter{From: from, To: to, Type: typ, Category: category}
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return f, fmt.Errorf("invalid limit %q", v)
		}
		f.Limit = n
	}
	if v := q.Get("offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return f, fmt.Errorf("invalid offset %q", v)
		}
		f.Offset = n
	}
	return f, nil
}

func parseAnalyticsFilter(r *http.Request) (domain.AnalyticsFilter, error) {
	q := r.URL.Query()
	from, to, typ, category, err := parseCommonFilter(q)
	if err != nil {
		return domain.AnalyticsFilter{}, err
	}
	return domain.AnalyticsFilter{From: from, To: to, Type: typ, Category: category}, nil
}

func parseCommonFilter(q map[string][]string) (from, to *time.Time, typ *domain.ItemType, category *string, err error) {
	get := func(k string) string {
		if v, ok := q[k]; ok && len(v) > 0 {
			return v[0]
		}
		return ""
	}
	if v := get("from"); v != "" {
		t, perr := parseDate(v)
		if perr != nil {
			return nil, nil, nil, nil, fmt.Errorf("invalid from: %w", perr)
		}
		from = &t
	}
	if v := get("to"); v != "" {
		t, perr := parseDate(v)
		if perr != nil {
			return nil, nil, nil, nil, fmt.Errorf("invalid to: %w", perr)
		}
		to = &t
	}
	if v := get("type"); v != "" {
		t := domain.ItemType(v)
		if !t.Valid() {
			return nil, nil, nil, nil, domain.ErrInvalidType
		}
		typ = &t
	}
	if v := get("category"); v != "" {
		category = &v
	}
	return from, to, typ, category, nil
}

func parseDate(s string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	return time.Parse("2006-01-02", s)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, err)
	case errors.Is(err, domain.ErrInvalidType),
		errors.Is(err, domain.ErrInvalidAmount),
		errors.Is(err, domain.ErrInvalidCategory),
		errors.Is(err, domain.ErrInvalidDate),
		errors.Is(err, domain.ErrInvalidRange):
		writeError(w, http.StatusBadRequest, err)
	default:
		writeError(w, http.StatusInternalServerError, err)
	}
}
