package domain

import (
	"errors"
	"strings"
	"time"
)

type ItemType string

const (
	ItemIncome  ItemType = "income"
	ItemExpense ItemType = "expense"
)

func (t ItemType) Valid() bool {
	return t == ItemIncome || t == ItemExpense
}

type Item struct {
	ID          int64     `json:"id"`
	Type        ItemType  `json:"type"`
	Amount      float64   `json:"amount"`
	Category    string    `json:"category"`
	Date        time.Time `json:"date"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

var (
	ErrInvalidType     = errors.New("invalid type: must be 'income' or 'expense'")
	ErrInvalidAmount   = errors.New("invalid amount: must be > 0")
	ErrInvalidCategory = errors.New("invalid category: must be non-empty")
	ErrInvalidDate     = errors.New("invalid date: must be set")
	ErrNotFound        = errors.New("item not found")
	ErrInvalidRange    = errors.New("invalid range: 'from' must be <= 'to'")
)

func (i *Item) Validate() error {
	if !i.Type.Valid() {
		return ErrInvalidType
	}
	if i.Amount <= 0 {
		return ErrInvalidAmount
	}
	if strings.TrimSpace(i.Category) == "" {
		return ErrInvalidCategory
	}
	if i.Date.IsZero() {
		return ErrInvalidDate
	}
	i.Category = strings.TrimSpace(i.Category)
	i.Description = strings.TrimSpace(i.Description)
	return nil
}

type ItemFilter struct {
	From     *time.Time
	To       *time.Time
	Type     *ItemType
	Category *string
	Limit    int
	Offset   int
}

type AnalyticsFilter struct {
	From     *time.Time
	To       *time.Time
	Type     *ItemType
	Category *string
}

func (f AnalyticsFilter) Validate() error {
	if f.From != nil && f.To != nil && f.From.After(*f.To) {
		return ErrInvalidRange
	}
	if f.Type != nil && !f.Type.Valid() {
		return ErrInvalidType
	}
	return nil
}

type Analytics struct {
	Count  int64   `json:"count"`
	Sum    float64 `json:"sum"`
	Avg    float64 `json:"avg"`
	Median float64 `json:"median"`
	P90    float64 `json:"p90"`
}
