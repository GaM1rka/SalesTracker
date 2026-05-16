package service

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"salestracker/backend/internal/domain"
)

type Sales struct {
	store Store
	now   func() time.Time
}

type CreateItemInput struct {
	Type       string
	Amount     float64
	Category   string
	OccurredAt time.Time
	Note       string
}

type UpdateItemInput struct {
	Type       string
	Amount     float64
	Category   string
	OccurredAt time.Time
	Note       string
}

type ListFilter struct {
	From     *time.Time
	To       *time.Time
	Type     string
	Category string
	Sort     string
	Order    string
	Limit    int
	Offset   int
}

type AnalyticsFilter struct {
	From    *time.Time
	To      *time.Time
	GroupBy string
}

func NewSales(store Store) *Sales {
	return &Sales{
		store: store,
		now:   time.Now,
	}
}

func (s *Sales) CreateItem(ctx context.Context, input CreateItemInput) (domain.Item, error) {
	if err := validateItem(input.Type, input.Amount, input.Category, input.OccurredAt); err != nil {
		return domain.Item{}, err
	}

	now := s.now().UTC()
	item := domain.Item{
		ID:         uuid.NewString(),
		Type:       domain.ItemType(input.Type),
		Amount:     input.Amount,
		Category:   normalize(input.Category),
		OccurredAt: input.OccurredAt.UTC(),
		Note:       strings.TrimSpace(input.Note),
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	return s.store.CreateItem(ctx, item)
}

func (s *Sales) ListItems(ctx context.Context, filter ListFilter) ([]domain.Item, error) {
	filter.Type = normalize(filter.Type)
	filter.Category = normalize(filter.Category)
	filter.Sort = normalize(filter.Sort)
	filter.Order = normalize(filter.Order)

	if filter.Type != "" && !validType(filter.Type) {
		return nil, ErrInvalidListQuery
	}
	if filter.From != nil && filter.To != nil && filter.From.After(*filter.To) {
		return nil, ErrInvalidDateRange
	}
	if filter.Sort != "" && !validSort(filter.Sort) {
		return nil, ErrInvalidListQuery
	}
	if filter.Order != "" && filter.Order != "asc" && filter.Order != "desc" {
		return nil, ErrInvalidListQuery
	}
	if filter.Limit <= 0 || filter.Limit > 500 {
		filter.Limit = 100
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}

	return s.store.ListItems(ctx, filter)
}

func (s *Sales) GetItem(ctx context.Context, id string) (domain.Item, error) {
	if _, err := uuid.Parse(id); err != nil {
		return domain.Item{}, ErrItemNotFound
	}
	return s.store.GetItem(ctx, id)
}

func (s *Sales) UpdateItem(ctx context.Context, id string, input UpdateItemInput) (domain.Item, error) {
	if _, err := uuid.Parse(id); err != nil {
		return domain.Item{}, ErrItemNotFound
	}
	if err := validateItem(input.Type, input.Amount, input.Category, input.OccurredAt); err != nil {
		return domain.Item{}, err
	}

	input.Type = normalize(input.Type)
	input.Category = normalize(input.Category)
	input.Note = strings.TrimSpace(input.Note)
	input.OccurredAt = input.OccurredAt.UTC()

	return s.store.UpdateItem(ctx, id, input)
}

func (s *Sales) DeleteItem(ctx context.Context, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return ErrItemNotFound
	}
	return s.store.DeleteItem(ctx, id)
}

func (s *Sales) Analytics(ctx context.Context, filter AnalyticsFilter) (domain.Analytics, error) {
	filter.GroupBy = normalize(filter.GroupBy)
	if filter.From != nil && filter.To != nil && filter.From.After(*filter.To) {
		return domain.Analytics{}, ErrInvalidDateRange
	}
	if filter.GroupBy != "" && !validGroupBy(filter.GroupBy) {
		return domain.Analytics{}, ErrInvalidListQuery
	}

	analytics, err := s.store.Analytics(ctx, filter)
	if err != nil {
		return domain.Analytics{}, err
	}
	analytics.From = filter.From
	analytics.To = filter.To
	analytics.GroupBy = filter.GroupBy

	if filter.GroupBy != "" {
		groups, err := s.store.GroupedAnalytics(ctx, filter)
		if err != nil {
			return domain.Analytics{}, err
		}
		analytics.Groups = groups
	}

	return analytics, nil
}

func validateItem(itemType string, amount float64, category string, occurredAt time.Time) error {
	if !validType(normalize(itemType)) || amount < 0 || amount > 999999999 || normalize(category) == "" || occurredAt.IsZero() {
		return ErrInvalidItem
	}
	return nil
}

func validType(value string) bool {
	return value == string(domain.ItemTypeIncome) || value == string(domain.ItemTypeExpense)
}

func validGroupBy(value string) bool {
	switch value {
	case "day", "week", "month", "category", "type":
		return true
	default:
		return false
	}
}

func validSort(value string) bool {
	switch value {
	case "occurred_at", "amount", "category", "type", "created_at":
		return true
	default:
		return false
	}
}

func normalize(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}
