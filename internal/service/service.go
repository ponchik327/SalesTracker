package service

import (
	"context"
	"fmt"

	"github.com/ponchik327/SalesTracker/internal/domain"
)

//go:generate mockery

type ItemRepository interface {
	Create(ctx context.Context, item *domain.Item) (*domain.Item, error)
	Update(ctx context.Context, item *domain.Item) (*domain.Item, error)
	Delete(ctx context.Context, id int64) error
	GetByID(ctx context.Context, id int64) (*domain.Item, error)
	List(ctx context.Context, f domain.ItemFilter) ([]domain.Item, error)
}

type Analytics interface {
	Analytics(ctx context.Context, f domain.AnalyticsFilter) (domain.Analytics, error)
}

type ItemService struct {
	repo ItemRepository
}

func NewItemService(repo ItemRepository) *ItemService {
	return &ItemService{repo: repo}
}

func (s *ItemService) Create(ctx context.Context, item *domain.Item) (*domain.Item, error) {
	if err := item.Validate(); err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, item)
}

func (s *ItemService) Update(ctx context.Context, item *domain.Item) (*domain.Item, error) {
	if err := item.Validate(); err != nil {
		return nil, err
	}
	if item.ID <= 0 {
		return nil, fmt.Errorf("%w: id must be > 0", domain.ErrNotFound)
	}
	return s.repo.Update(ctx, item)
}

func (s *ItemService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return domain.ErrNotFound
	}
	return s.repo.Delete(ctx, id)
}

func (s *ItemService) Get(ctx context.Context, id int64) (*domain.Item, error) {
	if id <= 0 {
		return nil, domain.ErrNotFound
	}
	return s.repo.GetByID(ctx, id)
}

func (s *ItemService) List(ctx context.Context, f domain.ItemFilter) ([]domain.Item, error) {
	if f.From != nil && f.To != nil && f.From.After(*f.To) {
		return nil, domain.ErrInvalidRange
	}
	if f.Type != nil && !f.Type.Valid() {
		return nil, domain.ErrInvalidType
	}
	if f.Limit < 0 {
		f.Limit = 0
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	return s.repo.List(ctx, f)
}

type AnalyticsService struct {
	repo Analytics
}

func NewAnalyticsService(repo Analytics) *AnalyticsService {
	return &AnalyticsService{repo: repo}
}

func (s *AnalyticsService) Analytics(ctx context.Context, f domain.AnalyticsFilter) (domain.Analytics, error) {
	if err := f.Validate(); err != nil {
		return domain.Analytics{}, err
	}
	return s.repo.Analytics(ctx, f)
}
