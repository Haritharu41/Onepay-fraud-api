package model

import "time"

var (
	RuleTypes = []string{"AMOUNT_LIMIT", "VELOCITY", "BLACKLIST", "COUNTRY"}
	Actions   = []string{"ALLOW", "REVIEW", "REJECT"}
	Statuses  = []string{"ACTIVE", "INACTIVE"}
)

const (
	TypeAmountLimit = "AMOUNT_LIMIT"
	TypeVelocity    = "VELOCITY"

	DefaultPriority = 100
	DefaultStatus   = "ACTIVE"
)

// Rule is one row of tb_fraud_rules and also the JSON we return.
//
// NOTE: threshold_value is NUMERIC(18,2) in the DB but float64 here, to keep the code simple.
// Best practice for money is a decimal type (e.g. shopspring/decimal) to avoid float rounding.
type Rule struct {
	RuleID         int64      `json:"rule_id"`
	RuleCode       string     `json:"rule_code"`
	RuleName       string     `json:"rule_name"`
	Description    *string    `json:"description"`
	RuleType       string     `json:"rule_type"`
	ThresholdValue *float64   `json:"threshold_value"`
	TimeWindowMin  *int       `json:"time_window_min"`
	Action         string     `json:"action"`
	Priority       int        `json:"priority"`
	Status         string     `json:"status"`
	CreatedBy      string     `json:"created_by"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedBy      *string    `json:"updated_by"`
	UpdatedAt      *time.Time `json:"updated_at"`
}

// ListFilter carries the optional query-string filters of the list API.
type ListFilter struct {
	Status   string
	RuleType string
	Page     int
	Size     int
}

type RuleInput struct {
	RuleCode       string // ignored on update: rule_code is immutable
	RuleName       string
	Description    *string
	RuleType       string
	ThresholdValue *float64
	TimeWindowMin  *int
	Action         string
	Priority       *int
	Status         *string
	Actor          string // created_by on create, updated_by on update
}
