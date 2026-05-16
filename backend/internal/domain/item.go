package domain

import "time"

type ItemType string

const (
	ItemTypeIncome  ItemType = "income"
	ItemTypeExpense ItemType = "expense"
)

type Item struct {
	ID         string    `json:"id"`
	Type       ItemType  `json:"type"`
	Amount     float64   `json:"amount"`
	Category   string    `json:"category"`
	OccurredAt time.Time `json:"occurred_at"`
	Note       string    `json:"note,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Analytics struct {
	From         *time.Time `json:"from,omitempty"`
	To           *time.Time `json:"to,omitempty"`
	Count        int64      `json:"count"`
	Sum          float64    `json:"sum"`
	IncomeSum    float64    `json:"income_sum"`
	ExpenseSum   float64    `json:"expense_sum"`
	NetSum       float64    `json:"net_sum"`
	Average      float64    `json:"avg"`
	Median       float64    `json:"median"`
	Percentile90 float64    `json:"p90"`
	GroupBy      string     `json:"group_by,omitempty"`
	Groups       []Group    `json:"groups,omitempty"`
}

type Group struct {
	Key          string  `json:"key"`
	Count        int64   `json:"count"`
	Sum          float64 `json:"sum"`
	IncomeSum    float64 `json:"income_sum"`
	ExpenseSum   float64 `json:"expense_sum"`
	NetSum       float64 `json:"net_sum"`
	Average      float64 `json:"avg"`
	Median       float64 `json:"median"`
	Percentile90 float64 `json:"p90"`
}
