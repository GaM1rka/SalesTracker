package service

import (
	"context"

	"salestracker/backend/internal/domain"
)

type Store interface {
	CreateItem(ctx context.Context, item domain.Item) (domain.Item, error)
	ListItems(ctx context.Context, filter ListFilter) ([]domain.Item, error)
	GetItem(ctx context.Context, id string) (domain.Item, error)
	UpdateItem(ctx context.Context, id string, input UpdateItemInput) (domain.Item, error)
	DeleteItem(ctx context.Context, id string) error
	Analytics(ctx context.Context, filter AnalyticsFilter) (domain.Analytics, error)
	GroupedAnalytics(ctx context.Context, filter AnalyticsFilter) ([]domain.Group, error)
}
