package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"

	"github.com/ponchik327/SalesTracker/internal/domain"
)

type ItemRepository struct {
	pg *pgxdriver.Postgres
}

func NewItemRepository(pg *pgxdriver.Postgres) *ItemRepository {
	return &ItemRepository{pg: pg}
}

const itemColumns = "id, type, amount, category, date, description, created_at, updated_at"

func (r *ItemRepository) Create(ctx context.Context, item *domain.Item) (*domain.Item, error) {
	q, args, err := r.pg.Builder.
		Insert("items").
		Columns("type", "amount", "category", "date", "description").
		Values(item.Type, item.Amount, item.Category, item.Date, item.Description).
		Suffix("RETURNING " + itemColumns).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build insert: %w", err)
	}

	out := &domain.Item{}
	if err := r.pg.Pool.QueryRow(ctx, q, args...).Scan(
		&out.ID, &out.Type, &out.Amount, &out.Category, &out.Date,
		&out.Description, &out.CreatedAt, &out.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("insert item: %w", err)
	}
	return out, nil
}

func (r *ItemRepository) Update(ctx context.Context, item *domain.Item) (*domain.Item, error) {
	q, args, err := r.pg.Builder.
		Update("items").
		Set("type", item.Type).
		Set("amount", item.Amount).
		Set("category", item.Category).
		Set("date", item.Date).
		Set("description", item.Description).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"id": item.ID}).
		Suffix("RETURNING " + itemColumns).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build update: %w", err)
	}

	out := &domain.Item{}
	err = r.pg.Pool.QueryRow(ctx, q, args...).Scan(
		&out.ID, &out.Type, &out.Amount, &out.Category, &out.Date,
		&out.Description, &out.CreatedAt, &out.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update item: %w", err)
	}
	return out, nil
}

func (r *ItemRepository) Delete(ctx context.Context, id int64) error {
	q, args, err := r.pg.Builder.Delete("items").Where(sq.Eq{"id": id}).ToSql()
	if err != nil {
		return fmt.Errorf("build delete: %w", err)
	}
	tag, err := r.pg.Pool.Exec(ctx, q, args...)
	if err != nil {
		return fmt.Errorf("delete item: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ItemRepository) GetByID(ctx context.Context, id int64) (*domain.Item, error) {
	q, args, err := r.pg.Builder.
		Select(itemColumns).
		From("items").
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build select: %w", err)
	}
	out := &domain.Item{}
	err = r.pg.Pool.QueryRow(ctx, q, args...).Scan(
		&out.ID, &out.Type, &out.Amount, &out.Category, &out.Date,
		&out.Description, &out.CreatedAt, &out.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("select item: %w", err)
	}
	return out, nil
}

func (r *ItemRepository) List(ctx context.Context, f domain.ItemFilter) ([]domain.Item, error) {
	b := r.pg.Builder.Select(itemColumns).From("items").OrderBy("date DESC", "id DESC")
	b = applyItemFilters(b, f.From, f.To, f.Type, f.Category)

	if f.Limit > 0 {
		b = b.Limit(uint64(f.Limit))
	}
	if f.Offset > 0 {
		b = b.Offset(uint64(f.Offset))
	}

	q, args, err := b.ToSql()
	if err != nil {
		return nil, fmt.Errorf("build list: %w", err)
	}

	rows, err := r.pg.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("list items: %w", err)
	}
	defer rows.Close()

	result := make([]domain.Item, 0, 64)
	for rows.Next() {
		var it domain.Item
		if err := rows.Scan(&it.ID, &it.Type, &it.Amount, &it.Category, &it.Date,
			&it.Description, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan item: %w", err)
		}
		result = append(result, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}
	return result, nil
}

func (r *ItemRepository) Analytics(ctx context.Context, f domain.AnalyticsFilter) (domain.Analytics, error) {
	b := r.pg.Builder.Select(
		"COALESCE(COUNT(*), 0)",
		"COALESCE(SUM(amount), 0)",
		"COALESCE(AVG(amount), 0)",
		"COALESCE(PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY amount), 0)",
		"COALESCE(PERCENTILE_CONT(0.9) WITHIN GROUP (ORDER BY amount), 0)",
	).From("items")
	b = applyItemFilters(b, f.From, f.To, f.Type, f.Category)

	q, args, err := b.ToSql()
	if err != nil {
		return domain.Analytics{}, fmt.Errorf("build analytics: %w", err)
	}

	var a domain.Analytics
	if err := r.pg.Pool.QueryRow(ctx, q, args...).Scan(&a.Count, &a.Sum, &a.Avg, &a.Median, &a.P90); err != nil {
		return domain.Analytics{}, fmt.Errorf("analytics query: %w", err)
	}
	return a, nil
}

func applyItemFilters(b sq.SelectBuilder, from, to *time.Time, typ *domain.ItemType, category *string) sq.SelectBuilder {
	if from != nil {
		b = b.Where(sq.GtOrEq{"date": *from})
	}
	if to != nil {
		b = b.Where(sq.LtOrEq{"date": *to})
	}
	if typ != nil {
		b = b.Where(sq.Eq{"type": *typ})
	}
	if category != nil {
		b = b.Where(sq.Eq{"category": *category})
	}
	return b
}
