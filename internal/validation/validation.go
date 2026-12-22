package validation

import (
	"fmt"
	"strings"

	"tb_fraud_rules/internal/model"
)

// ValidateFilter checks the query-string filters of the list API.
func ValidateFilter(f model.ListFilter) []string {
	var errs []string
	if f.Status != "" && !contains(model.Statuses, f.Status) {
		errs = append(errs, "status must be one of "+strings.Join(model.Statuses, " | "))
	}
	if f.RuleType != "" && !contains(model.RuleTypes, f.RuleType) {
		errs = append(errs, "rule_type must be one of "+strings.Join(model.RuleTypes, " | "))
	}
	return errs
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

// ValidateRule checks a create/update payload. An empty result means valid.
func ValidateRule(in model.RuleInput, isCreate bool) []string {
	var errs []string
	add := func(format string, a ...any) { errs = append(errs, fmt.Sprintf(format, a...)) }

	// rule_code is only sent on create; on update it cannot change.
	if isCreate {
		if strings.TrimSpace(in.RuleCode) == "" {
			add("rule_code is required")
		} else if len(in.RuleCode) > 15 {
			add("rule_code must be at most 15 characters")
		}
	}
	if strings.TrimSpace(in.RuleName) == "" {
		add("rule_name is required")
	} else if len(in.RuleName) > 100 {
		add("rule_name must be at most 100 characters")
	}

	if in.RuleType == "" {
		add("rule_type is required")
	} else if !contains(model.RuleTypes, in.RuleType) {
		add("rule_type must be one of %s", strings.Join(model.RuleTypes, " | "))
	}
	if in.Action == "" {
		add("action is required")
	} else if !contains(model.Actions, in.Action) {
		add("action must be one of %s", strings.Join(model.Actions, " | "))
	}

	// Rules that depend on rule_type.
	switch in.RuleType {
	case model.TypeVelocity:
		if in.ThresholdValue == nil || *in.ThresholdValue <= 0 {
			add("threshold_value must be > 0 when rule_type is VELOCITY")
		}
		if in.TimeWindowMin == nil || *in.TimeWindowMin <= 0 {
			add("time_window_min must be > 0 when rule_type is VELOCITY")
		}
	case model.TypeAmountLimit:
		if in.ThresholdValue == nil || *in.ThresholdValue <= 0 {
			add("threshold_value must be > 0 when rule_type is AMOUNT_LIMIT")
		}
	}
	// NUMERIC(18,2) holds at most 16 digits before the decimal point; larger values would be a DB error.
	if in.ThresholdValue != nil && *in.ThresholdValue >= 1e16 {
		add("threshold_value is too large")
	}

	if in.Priority != nil && (*in.Priority < 1 || *in.Priority > 999) {
		add("priority must be between 1 and 999")
	}
	if in.Status != nil && !contains(model.Statuses, *in.Status) {
		add("status must be one of %s", strings.Join(model.Statuses, " | "))
	}

	who := "updated_by"
	if isCreate {
		who = "created_by"
	}
	if strings.TrimSpace(in.Actor) == "" {
		add("%s is required", who)
	} else if len(in.Actor) > 50 {
		add("%s must be at most 50 characters", who)
	}
	return errs
}
