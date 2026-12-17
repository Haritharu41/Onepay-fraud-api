package service

import (
	"context"
	"strings"

	"tb_fraud_rules/internal/apperror"
	"tb_fraud_rules/internal/model"
	"tb_fraud_rules/internal/validation"
)

// Repository is what the service needs from the data layer.
type Repository interface {
	List(ctx context.Context, f model.ListFilter) ([]model.Rule, int64, error)
	GetByID(ctx context.Context, id int64) (*model.Rule, error)
	Create(ctx context.Context, in model.RuleInput) (*model.Rule, error)
	Update(ctx context.Context, id int64, in model.RuleInput) (*model.Rule, error)
}

type RuleService struct{ repo Repository }

func NewRuleService(repo Repository) *RuleService { return &RuleService{repo: repo} }

const (
	DefaultPageSize = 20
	MaxPageSize     = 100 // stops a client asking for size=1000000
)

func (s *RuleService) List(ctx context.Context, f model.ListFilter) ([]model.Rule, int64, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Size < 1 {
		f.Size = DefaultPageSize
	}
	if f.Size > MaxPageSize {
		f.Size = MaxPageSize
	}
	if errs := validation.ValidateFilter(f); len(errs) > 0 {
		return nil, 0, apperror.InvalidInput(strings.Join(errs, "; "))
	}
	return s.repo.List(ctx, f)
}

func (s *RuleService) Get(ctx context.Context, id int64) (*model.Rule, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *RuleService) Create(ctx context.Context, in model.RuleInput) (*model.Rule, error) {
	in.RuleCode = strings.TrimSpace(in.RuleCode)
	in.RuleName = strings.TrimSpace(in.RuleName)
	in.Actor = strings.TrimSpace(in.Actor)

	if errs := validation.ValidateRule(in, true); len(errs) > 0 {
		return nil, apperror.InvalidInput(strings.Join(errs, "; "))
	}
	// Same defaults as the table definition.
	if in.Priority == nil {
		p := model.DefaultPriority
		in.Priority = &p
	}
	if in.Status == nil {
		st := model.DefaultStatus
		in.Status = &st
	}
	return s.repo.Create(ctx, in)
}

// Update uses PUT semantics. rule_code and created_by may be echoed back by the client,
// but if they differ from the stored values the request is rejected.
func (s *RuleService) Update(ctx context.Context, id int64, in model.RuleInput, ruleCode, createdBy *string) (*model.Rule, error) {
	current, err := s.repo.GetByID(ctx, id) // returns 404 if the id does not exist
	if err != nil {
		return nil, err
	}
	if ruleCode != nil && *ruleCode != current.RuleCode {
		return nil, apperror.InvalidInput("rule_code cannot be modified")
	}
	if createdBy != nil && *createdBy != current.CreatedBy {
		return nil, apperror.InvalidInput("created_by cannot be modified")
	}

	in.RuleName = strings.TrimSpace(in.RuleName)
	in.Actor = strings.TrimSpace(in.Actor)
	if errs := validation.ValidateRule(in, false); len(errs) > 0 {
		return nil, apperror.InvalidInput(strings.Join(errs, "; "))
	}
	// Priority and status keep their current value when the client leaves them out.
	if in.Priority == nil {
		p := current.Priority
		in.Priority = &p
	}
	if in.Status == nil {
		st := current.Status
		in.Status = &st
	}
	return s.repo.Update(ctx, id, in)
}
