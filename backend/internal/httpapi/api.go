package httpapi

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"salestracker/backend/internal/domain"
	"salestracker/backend/internal/service"
	"salestracker/backend/pkg/response"
)

type API struct {
	sales  *service.Sales
	logger *slog.Logger
}

type itemRequest struct {
	Type       string  `json:"type"`
	Amount     float64 `json:"amount"`
	Category   string  `json:"category"`
	OccurredAt string  `json:"occurred_at"`
	Note       string  `json:"note"`
}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) createItem(w http.ResponseWriter, r *http.Request) {
	input, ok := a.decodeItem(w, r)
	if !ok {
		return
	}

	item, err := a.sales.CreateItem(r.Context(), service.CreateItemInput(input))
	if err != nil {
		a.writeServiceError(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, item)
}

func (a *API) listItems(w http.ResponseWriter, r *http.Request) {
	filter, ok := parseListFilter(w, r)
	if !ok {
		return
	}

	items, err := a.sales.ListItems(r.Context(), filter)
	if err != nil {
		a.writeServiceError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, items)
}

func (a *API) getItem(w http.ResponseWriter, r *http.Request) {
	item, err := a.sales.GetItem(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		a.writeServiceError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, item)
}

func (a *API) updateItem(w http.ResponseWriter, r *http.Request) {
	input, ok := a.decodeItem(w, r)
	if !ok {
		return
	}

	item, err := a.sales.UpdateItem(r.Context(), chi.URLParam(r, "id"), service.UpdateItemInput(input))
	if err != nil {
		a.writeServiceError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, item)
}

func (a *API) deleteItem(w http.ResponseWriter, r *http.Request) {
	if err := a.sales.DeleteItem(r.Context(), chi.URLParam(r, "id")); err != nil {
		a.writeServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (a *API) analytics(w http.ResponseWriter, r *http.Request) {
	filter, ok := parseAnalyticsFilter(w, r)
	if !ok {
		return
	}

	analytics, err := a.sales.Analytics(r.Context(), filter)
	if err != nil {
		a.writeServiceError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, analytics)
}

func (a *API) exportItemsCSV(w http.ResponseWriter, r *http.Request) {
	filter, ok := parseListFilter(w, r)
	if !ok {
		return
	}
	filter.Limit = 500

	items, err := a.sales.ListItems(r.Context(), filter)
	if err != nil {
		a.writeServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", `attachment; filename="salestracker-items.csv"`)
	writer := csv.NewWriter(w)
	_ = writer.Write([]string{"id", "type", "amount", "category", "occurred_at", "note", "created_at", "updated_at"})
	for _, item := range items {
		_ = writer.Write(itemCSVRecord(item))
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		a.logger.Error("csv write failed", "error", err)
	}
}

func (a *API) decodeItem(w http.ResponseWriter, r *http.Request) (service.CreateItemInput, bool) {
	var request itemRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return service.CreateItemInput{}, false
	}

	occurredAt, err := parseDateTime(request.OccurredAt)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "occurred_at must be a valid RFC3339 timestamp or YYYY-MM-DD date")
		return service.CreateItemInput{}, false
	}

	return service.CreateItemInput{
		Type:       request.Type,
		Amount:     request.Amount,
		Category:   request.Category,
		OccurredAt: occurredAt,
		Note:       request.Note,
	}, true
}

func parseListFilter(w http.ResponseWriter, r *http.Request) (service.ListFilter, bool) {
	query := r.URL.Query()
	from, to, ok := parseRange(w, r)
	if !ok {
		return service.ListFilter{}, false
	}

	limit := parseInt(query.Get("limit"), 100)
	offset := parseInt(query.Get("offset"), 0)
	return service.ListFilter{
		From:     from,
		To:       to,
		Type:     query.Get("type"),
		Category: query.Get("category"),
		Sort:     query.Get("sort"),
		Order:    query.Get("order"),
		Limit:    limit,
		Offset:   offset,
	}, true
}

func parseAnalyticsFilter(w http.ResponseWriter, r *http.Request) (service.AnalyticsFilter, bool) {
	from, to, ok := parseRange(w, r)
	if !ok {
		return service.AnalyticsFilter{}, false
	}
	return service.AnalyticsFilter{
		From:    from,
		To:      to,
		GroupBy: r.URL.Query().Get("group_by"),
	}, true
}

func parseRange(w http.ResponseWriter, r *http.Request) (*time.Time, *time.Time, bool) {
	var from *time.Time
	var to *time.Time

	if raw := r.URL.Query().Get("from"); raw != "" {
		value, err := parseDateTime(raw)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "from must be a valid RFC3339 timestamp or YYYY-MM-DD date")
			return nil, nil, false
		}
		from = &value
	}

	if raw := r.URL.Query().Get("to"); raw != "" {
		value, err := parseRangeEnd(raw)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "to must be a valid RFC3339 timestamp or YYYY-MM-DD date")
			return nil, nil, false
		}
		to = &value
	}

	return from, to, true
}

func parseDateTime(raw string) (time.Time, error) {
	if value, err := time.Parse(time.RFC3339, raw); err == nil {
		return value, nil
	}
	value, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return time.Time{}, err
	}
	return value, nil
}

func parseRangeEnd(raw string) (time.Time, error) {
	if value, err := time.Parse(time.RFC3339, raw); err == nil {
		return value, nil
	}
	value, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return time.Time{}, err
	}
	return value.AddDate(0, 0, 1).Add(-time.Nanosecond), nil
}

func parseInt(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}

func itemCSVRecord(item domain.Item) []string {
	return []string{
		item.ID,
		string(item.Type),
		strconv.FormatFloat(item.Amount, 'f', 2, 64),
		item.Category,
		item.OccurredAt.Format(time.RFC3339),
		item.Note,
		item.CreatedAt.Format(time.RFC3339),
		item.UpdatedAt.Format(time.RFC3339),
	}
}

func (a *API) writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidItem):
		response.Error(w, http.StatusBadRequest, "type must be income or expense, amount must be non-negative, category and occurred_at are required")
	case errors.Is(err, service.ErrInvalidDateRange):
		response.Error(w, http.StatusBadRequest, "from must be before to")
	case errors.Is(err, service.ErrInvalidListQuery):
		response.Error(w, http.StatusBadRequest, "invalid filter, sort, order, or group_by value")
	case errors.Is(err, service.ErrItemNotFound):
		response.Error(w, http.StatusNotFound, "item not found")
	default:
		a.logger.Error("request failed", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal server error")
	}
}
