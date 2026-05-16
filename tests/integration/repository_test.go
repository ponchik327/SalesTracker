//go:build integration

package integration_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ponchik327/SalesTracker/internal/domain"
	"github.com/ponchik327/SalesTracker/internal/repository"
)

func ptr[T any](v T) *T { return &v }

func TestRepository_CRUDAndAnalytics(t *testing.T) {
	truncateItems(t)
	repo := repository.NewItemRepository(pgPool)
	ctx := context.Background()

	day := func(d int) time.Time { return time.Date(2025, 1, d, 12, 0, 0, 0, time.UTC) }
	seed := []domain.Item{
		{Type: domain.ItemIncome, Amount: 100, Category: "salary", Date: day(1), Description: "a"},
		{Type: domain.ItemExpense, Amount: 20, Category: "food", Date: day(2)},
		{Type: domain.ItemExpense, Amount: 50, Category: "food", Date: day(3)},
		{Type: domain.ItemExpense, Amount: 80, Category: "food", Date: day(4)},
		{Type: domain.ItemExpense, Amount: 200, Category: "food", Date: day(5)},
	}
	for i := range seed {
		_, err := repo.Create(ctx, &seed[i])
		require.NoError(t, err)
	}

	t.Run("list all", func(t *testing.T) {
		items, err := repo.List(ctx, domain.ItemFilter{})
		require.NoError(t, err)
		assert.Len(t, items, 5)
	})

	t.Run("list filter by type and date range", func(t *testing.T) {
		typ := domain.ItemExpense
		items, err := repo.List(ctx, domain.ItemFilter{
			Type: &typ,
			From: ptr(day(2)),
			To:   ptr(day(4)),
		})
		require.NoError(t, err)
		assert.Len(t, items, 3)
	})

	t.Run("update + get + delete", func(t *testing.T) {
		all, _ := repo.List(ctx, domain.ItemFilter{Limit: 1})
		require.NotEmpty(t, all)
		target := all[0]
		target.Amount = 999
		upd, err := repo.Update(ctx, &target)
		require.NoError(t, err)
		assert.InDelta(t, 999.0, upd.Amount, 0.0001)

		got, err := repo.GetByID(ctx, target.ID)
		require.NoError(t, err)
		assert.InDelta(t, 999.0, got.Amount, 0.0001)

		require.NoError(t, repo.Delete(ctx, target.ID))
		_, err = repo.GetByID(ctx, target.ID)
		assert.ErrorIs(t, err, domain.ErrNotFound)
	})

	t.Run("delete not found", func(t *testing.T) {
		assert.ErrorIs(t, repo.Delete(ctx, 999999), domain.ErrNotFound)
	})
}

func TestRepository_Analytics(t *testing.T) {
	truncateItems(t)
	repo := repository.NewItemRepository(pgPool)
	ctx := context.Background()

	// food expenses: 20, 50, 80, 200
	day := func(d int) time.Time { return time.Date(2025, 2, d, 12, 0, 0, 0, time.UTC) }
	for _, amt := range []float64{20, 50, 80, 200} {
		_, err := repo.Create(ctx, &domain.Item{
			Type: domain.ItemExpense, Amount: amt, Category: "food", Date: day(1),
		})
		require.NoError(t, err)
	}
	_, err := repo.Create(ctx, &domain.Item{
		Type: domain.ItemIncome, Amount: 1000, Category: "salary", Date: day(1),
	})
	require.NoError(t, err)

	typ := domain.ItemExpense
	got, err := repo.Analytics(ctx, domain.AnalyticsFilter{Type: &typ})
	require.NoError(t, err)
	assert.Equal(t, int64(4), got.Count)
	assert.InDelta(t, 350.0, got.Sum, 0.001)
	assert.InDelta(t, 87.5, got.Avg, 0.001)
	// median of 20,50,80,200 = (50+80)/2 = 65
	assert.InDelta(t, 65.0, got.Median, 0.001)
	// p90 PERCENTILE_CONT of 4 sorted values [20,50,80,200] at 0.9 = 200*0.7+80*... = 164
	// Compute precisely: rank = 0.9*(4-1) = 2.7 -> between index 2 (80) and 3 (200), frac 0.7 -> 80 + 0.7*(200-80) = 164
	assert.InDelta(t, 164.0, got.P90, 0.001)
}
