package domain

import (
	"errors"
	"testing"
	"time"
)

func TestItemValidate(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name string
		in   Item
		err  error
	}{
		{"ok income", Item{Type: ItemIncome, Amount: 10, Category: "salary", Date: now}, nil},
		{"ok expense", Item{Type: ItemExpense, Amount: 5, Category: "food", Date: now}, nil},
		{"bad type", Item{Type: "weird", Amount: 1, Category: "c", Date: now}, ErrInvalidType},
		{"zero amount", Item{Type: ItemIncome, Amount: 0, Category: "c", Date: now}, ErrInvalidAmount},
		{"negative amount", Item{Type: ItemIncome, Amount: -1, Category: "c", Date: now}, ErrInvalidAmount},
		{"empty category", Item{Type: ItemIncome, Amount: 1, Category: "   ", Date: now}, ErrInvalidCategory},
		{"zero date", Item{Type: ItemIncome, Amount: 1, Category: "c"}, ErrInvalidDate},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.in.Validate()
			if !errors.Is(err, tc.err) {
				t.Fatalf("want %v, got %v", tc.err, err)
			}
		})
	}
}

func TestAnalyticsFilterValidate(t *testing.T) {
	earlier := time.Now()
	later := earlier.Add(time.Hour)
	if err := (AnalyticsFilter{From: &later, To: &earlier}).Validate(); !errors.Is(err, ErrInvalidRange) {
		t.Fatalf("want ErrInvalidRange, got %v", err)
	}
	badType := ItemType("nope")
	if err := (AnalyticsFilter{Type: &badType}).Validate(); !errors.Is(err, ErrInvalidType) {
		t.Fatalf("want ErrInvalidType, got %v", err)
	}
	if err := (AnalyticsFilter{From: &earlier, To: &later}).Validate(); err != nil {
		t.Fatalf("want nil, got %v", err)
	}
}
