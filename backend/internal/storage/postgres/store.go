package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"salestracker/backend/internal/domain"
	"salestracker/backend/internal/service"
)

type Store struct {
	pool *pgxpool.Pool
}

func New(ctx context.Context, databaseURL string) (*Store, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() {
	s.pool.Close()
}

func (s *Store) Pool() *pgxpool.Pool {
	return s.pool
}

func (s *Store) CreateItem(ctx context.Context, item domain.Item) (domain.Item, error) {
	const query = `
		INSERT INTO items (id, type, amount, category, occurred_at, note, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id::text, type, amount::float8, category, occurred_at, note, created_at, updated_at
	`
	return scanItem(s.pool.QueryRow(ctx, query, item.ID, item.Type, item.Amount, item.Category, item.OccurredAt, item.Note, item.CreatedAt, item.UpdatedAt))
}

func (s *Store) ListItems(ctx context.Context, filter service.ListFilter) ([]domain.Item, error) {
	where, args := filters(filter.From, filter.To, filter.Type, filter.Category)
	args = append(args, filter.Limit, filter.Offset)

	sortColumn := listSortColumn(filter.Sort)
	order := "DESC"
	if strings.EqualFold(filter.Order, "asc") {
		order = "ASC"
	}

	query := fmt.Sprintf(`
		SELECT id::text, type, amount::float8, category, occurred_at, note, created_at, updated_at
		FROM items
		%s
		ORDER BY %s %s, id DESC
		LIMIT $%d OFFSET $%d
	`, where, sortColumn, order, len(args)-1, len(args))

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.Item, 0)
	for rows.Next() {
		item, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) GetItem(ctx context.Context, id string) (domain.Item, error) {
	const query = `
		SELECT id::text, type, amount::float8, category, occurred_at, note, created_at, updated_at
		FROM items
		WHERE id = $1
	`
	item, err := scanItem(s.pool.QueryRow(ctx, query, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Item{}, service.ErrItemNotFound
	}
	return item, err
}

func (s *Store) UpdateItem(ctx context.Context, id string, input service.UpdateItemInput) (domain.Item, error) {
	const query = `
		UPDATE items
		SET type = $2,
			amount = $3,
			category = $4,
			occurred_at = $5,
			note = $6,
			updated_at = now()
		WHERE id = $1
		RETURNING id::text, type, amount::float8, category, occurred_at, note, created_at, updated_at
	`
	item, err := scanItem(s.pool.QueryRow(ctx, query, id, input.Type, input.Amount, input.Category, input.OccurredAt, input.Note))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Item{}, service.ErrItemNotFound
	}
	return item, err
}

func (s *Store) DeleteItem(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM items WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return service.ErrItemNotFound
	}
	return nil
}

func (s *Store) Analytics(ctx context.Context, filter service.AnalyticsFilter) (domain.Analytics, error) {
	where, args := filters(filter.From, filter.To, "", "")
	query := `
		SELECT
			COUNT(*)::bigint,
			COALESCE(SUM(amount), 0)::float8,
			COALESCE(SUM(amount) FILTER (WHERE type = 'income'), 0)::float8,
			COALESCE(SUM(amount) FILTER (WHERE type = 'expense'), 0)::float8,
			COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE -amount END), 0)::float8,
			COALESCE(AVG(amount), 0)::float8,
			COALESCE(percentile_cont(0.5) WITHIN GROUP (ORDER BY amount), 0)::float8,
			COALESCE(percentile_cont(0.9) WITHIN GROUP (ORDER BY amount), 0)::float8
		FROM items
		` + where

	var analytics domain.Analytics
	err := s.pool.QueryRow(ctx, query, args...).Scan(
		&analytics.Count,
		&analytics.Sum,
		&analytics.IncomeSum,
		&analytics.ExpenseSum,
		&analytics.NetSum,
		&analytics.Average,
		&analytics.Median,
		&analytics.Percentile90,
	)
	return analytics, err
}

func (s *Store) GroupedAnalytics(ctx context.Context, filter service.AnalyticsFilter) ([]domain.Group, error) {
	where, args := filters(filter.From, filter.To, "", "")
	expr := groupExpression(filter.GroupBy)
	query := fmt.Sprintf(`
		SELECT
			%s AS group_key,
			COUNT(*)::bigint,
			COALESCE(SUM(amount), 0)::float8,
			COALESCE(SUM(amount) FILTER (WHERE type = 'income'), 0)::float8,
			COALESCE(SUM(amount) FILTER (WHERE type = 'expense'), 0)::float8,
			COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE -amount END), 0)::float8,
			COALESCE(AVG(amount), 0)::float8,
			COALESCE(percentile_cont(0.5) WITHIN GROUP (ORDER BY amount), 0)::float8,
			COALESCE(percentile_cont(0.9) WITHIN GROUP (ORDER BY amount), 0)::float8
		FROM items
		%s
		GROUP BY group_key
		ORDER BY group_key ASC
	`, expr, where)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	groups := make([]domain.Group, 0)
	for rows.Next() {
		var group domain.Group
		if err := rows.Scan(
			&group.Key,
			&group.Count,
			&group.Sum,
			&group.IncomeSum,
			&group.ExpenseSum,
			&group.NetSum,
			&group.Average,
			&group.Median,
			&group.Percentile90,
		); err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}
	return groups, rows.Err()
}

type scanner interface {
	Scan(dest ...any) error
}

func scanItem(row scanner) (domain.Item, error) {
	var item domain.Item
	err := row.Scan(&item.ID, &item.Type, &item.Amount, &item.Category, &item.OccurredAt, &item.Note, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

func filters(from, to *time.Time, itemType, category string) (string, []any) {
	clauses := make([]string, 0, 4)
	args := make([]any, 0, 4)

	if from != nil {
		args = append(args, *from)
		clauses = append(clauses, fmt.Sprintf("occurred_at >= $%d", len(args)))
	}
	if to != nil {
		args = append(args, *to)
		clauses = append(clauses, fmt.Sprintf("occurred_at <= $%d", len(args)))
	}
	if itemType != "" {
		args = append(args, itemType)
		clauses = append(clauses, fmt.Sprintf("type = $%d", len(args)))
	}
	if category != "" {
		args = append(args, category)
		clauses = append(clauses, fmt.Sprintf("category = $%d", len(args)))
	}

	if len(clauses) == 0 {
		return "", args
	}
	return "WHERE " + strings.Join(clauses, " AND "), args
}

func listSortColumn(sort string) string {
	switch sort {
	case "amount":
		return "amount"
	case "category":
		return "category"
	case "type":
		return "type"
	case "created_at":
		return "created_at"
	default:
		return "occurred_at"
	}
}

func groupExpression(groupBy string) string {
	switch groupBy {
	case "week":
		return "to_char(date_trunc('week', occurred_at), 'YYYY-MM-DD')"
	case "month":
		return "to_char(date_trunc('month', occurred_at), 'YYYY-MM')"
	case "category":
		return "category"
	case "type":
		return "type"
	default:
		return "to_char(date_trunc('day', occurred_at), 'YYYY-MM-DD')"
	}
}
