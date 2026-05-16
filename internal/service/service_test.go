package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/ponchik327/SalesTracker/internal/domain"
	"github.com/ponchik327/SalesTracker/internal/service"
	mocksvc "github.com/ponchik327/SalesTracker/mocks/service"
)

func validItem() *domain.Item {
	return &domain.Item{
		Type:     domain.ItemIncome,
		Amount:   100,
		Category: "salary",
		Date:     time.Now(),
	}
}

func TestItemService_Create(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	t.Run("ok", func(t *testing.T) {
		t.Parallel()
		repo := mocksvc.NewItemRepository(t)
		in := validItem()
		out := *in
		out.ID = 42
		repo.EXPECT().Create(ctx, in).Return(&out, nil).Once()
		svc := service.NewItemService(repo)
		got, err := svc.Create(ctx, in)
		require.NoError(t, err)
		assert.Equal(t, int64(42), got.ID)
	})
	t.Run("validation failure does not call repo", func(t *testing.T) {
		t.Parallel()
		repo := mocksvc.NewItemRepository(t)
		svc := service.NewItemService(repo)
		_, err := svc.Create(ctx, &domain.Item{Type: domain.ItemIncome, Amount: 0, Category: "c", Date: time.Now()})
		assert.ErrorIs(t, err, domain.ErrInvalidAmount)
	})
}

func TestItemService_Update(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo := mocksvc.NewItemRepository(t)
	in := validItem()
	in.ID = 7
	repo.EXPECT().Update(ctx, in).Return(in, nil).Once()
	svc := service.NewItemService(repo)
	got, err := svc.Update(ctx, in)
	require.NoError(t, err)
	assert.Equal(t, int64(7), got.ID)
}

func TestItemService_Delete(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	t.Run("ok", func(t *testing.T) {
		t.Parallel()
		repo := mocksvc.NewItemRepository(t)
		repo.EXPECT().Delete(ctx, int64(3)).Return(nil).Once()
		svc := service.NewItemService(repo)
		assert.NoError(t, svc.Delete(ctx, 3))
	})
	t.Run("bad id", func(t *testing.T) {
		t.Parallel()
		repo := mocksvc.NewItemRepository(t)
		svc := service.NewItemService(repo)
		assert.ErrorIs(t, svc.Delete(ctx, 0), domain.ErrNotFound)
	})
}

func TestItemService_List(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	t.Run("invalid range", func(t *testing.T) {
		t.Parallel()
		repo := mocksvc.NewItemRepository(t)
		svc := service.NewItemService(repo)
		later := time.Now()
		earlier := later.Add(-time.Hour)
		_, err := svc.List(ctx, domain.ItemFilter{From: &later, To: &earlier})
		assert.ErrorIs(t, err, domain.ErrInvalidRange)
	})
	t.Run("delegates", func(t *testing.T) {
		t.Parallel()
		repo := mocksvc.NewItemRepository(t)
		repo.EXPECT().List(ctx, mock.AnythingOfType("domain.ItemFilter")).Return([]domain.Item{}, nil).Once()
		svc := service.NewItemService(repo)
		_, err := svc.List(ctx, domain.ItemFilter{Limit: -1, Offset: -1})
		assert.NoError(t, err)
	})
}

func TestAnalyticsService(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	t.Run("validation", func(t *testing.T) {
		t.Parallel()
		repo := mocksvc.NewAnalytics(t)
		svc := service.NewAnalyticsService(repo)
		bad := domain.ItemType("x")
		_, err := svc.Analytics(ctx, domain.AnalyticsFilter{Type: &bad})
		assert.ErrorIs(t, err, domain.ErrInvalidType)
	})
	t.Run("delegates", func(t *testing.T) {
		t.Parallel()
		repo := mocksvc.NewAnalytics(t)
		repo.EXPECT().Analytics(ctx, mock.AnythingOfType("domain.AnalyticsFilter")).
			Return(domain.Analytics{Count: 3, Sum: 100}, nil).Once()
		svc := service.NewAnalyticsService(repo)
		got, err := svc.Analytics(ctx, domain.AnalyticsFilter{})
		require.NoError(t, err)
		assert.Equal(t, int64(3), got.Count)
	})
	t.Run("propagates error", func(t *testing.T) {
		t.Parallel()
		repo := mocksvc.NewAnalytics(t)
		boom := errors.New("boom")
		repo.EXPECT().Analytics(ctx, mock.Anything).Return(domain.Analytics{}, boom).Once()
		svc := service.NewAnalyticsService(repo)
		_, err := svc.Analytics(ctx, domain.AnalyticsFilter{})
		assert.ErrorIs(t, err, boom)
	})
}
