package validation

import (
	"strings"
	"testing"

	"tb_fraud_rules/internal/model"
)

func f64(v float64) *float64 { return &v }
func intp(v int) *int        { return &v }
func strp(v string) *string  { return &v }

// valid returns a correct AMOUNT_LIMIT rule; each test breaks one thing.
func valid() model.RuleInput {
	return model.RuleInput{
		RuleCode: "AMT_002", RuleName: "Over 100M", RuleType: "AMOUNT_LIMIT",
		ThresholdValue: f64(100000000), Action: "REJECT", Priority: intp(8), Actor: "quanghn",
	}
}

func TestValidateRule(t *testing.T) {
	tests := []struct {
		name     string
		mutate   func(*model.RuleInput)
		isCreate bool
		wantErr  string // text the error must contain; "" means the input is valid
	}{
		{"valid", func(*model.RuleInput) {}, true, ""},
		{"missing rule_code", func(r *model.RuleInput) { r.RuleCode = "" }, true, "rule_code is required"},
		{"rule_code not needed on update", func(r *model.RuleInput) { r.RuleCode = "" }, false, ""},
		{"missing rule_name", func(r *model.RuleInput) { r.RuleName = " " }, true, "rule_name is required"},
		{"bad rule_type", func(r *model.RuleInput) { r.RuleType = "FOO" }, true, "rule_type must be one of"},
		{"missing action", func(r *model.RuleInput) { r.Action = "" }, true, "action is required"},
		{"bad action", func(r *model.RuleInput) { r.Action = "BLOCK" }, true, "action must be one of"},
		{"amount needs threshold", func(r *model.RuleInput) { r.ThresholdValue = nil }, true, "threshold_value must be > 0"},
		{"amount threshold zero", func(r *model.RuleInput) { r.ThresholdValue = f64(0) }, true, "threshold_value must be > 0"},
		{"velocity ok", func(r *model.RuleInput) {
			r.RuleType = "VELOCITY"
			r.ThresholdValue = f64(5)
			r.TimeWindowMin = intp(10)
		}, true, ""},
		{"velocity needs window", func(r *model.RuleInput) {
			r.RuleType = "VELOCITY"
			r.ThresholdValue = f64(5)
		}, true, "time_window_min must be > 0"},
		{"country needs no threshold", func(r *model.RuleInput) {
			r.RuleType = "COUNTRY"
			r.ThresholdValue = nil
		}, true, ""},
		{"priority too low", func(r *model.RuleInput) { r.Priority = intp(0) }, true, "priority must be between 1 and 999"},
		{"priority too high", func(r *model.RuleInput) { r.Priority = intp(1000) }, true, "priority must be between 1 and 999"},
		{"priority upper boundary", func(r *model.RuleInput) { r.Priority = intp(999) }, true, ""},
		{"bad status", func(r *model.RuleInput) { r.Status = strp("DELETED") }, false, "status must be one of"},
		{"inactive is ok", func(r *model.RuleInput) { r.Status = strp("INACTIVE") }, false, ""},
		{"missing created_by", func(r *model.RuleInput) { r.Actor = "" }, true, "created_by is required"},
		{"missing updated_by", func(r *model.RuleInput) { r.Actor = "" }, false, "updated_by is required"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := valid()
			tt.mutate(&in)
			got := strings.Join(ValidateRule(in, tt.isCreate), "; ")
			if tt.wantErr == "" && got != "" {
				t.Fatalf("expected valid, got: %s", got)
			}
			if tt.wantErr != "" && !strings.Contains(got, tt.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tt.wantErr, got)
			}
		})
	}
}
