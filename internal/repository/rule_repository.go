package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"tb_fraud_rules/internal/apperror"
	"tb_fraud_rules/internal/model"
)

const ruleColumns = `rule_id, rule_code, rule_name, description, rule_type,
	threshold_value::float8, time_window_min, action, priority, status,
	created_by, created_at, updated_by, updated_at`

type RuleRepository struct{ pool *pgxpool.Pool }

func NewRuleRepository(pool *pgxpool.Pool) *RuleRepository {
	return &RuleRepository{pool: pool}
}

func scanRule(row pgx.Row) (*model.Rule, error) {
	var r model.Rule
	err := row.Scan(&r.RuleID, &r.RuleCode, &r.RuleName, &r.Description, &r.RuleType,
		&r.ThresholdValue, &r.TimeWindowMin, &r.Action, &r.Priority, &r.Status,
		&r.CreatedBy, &r.CreatedAt, &r.UpdatedBy, &r.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &r, nil
}
func (r *RuleRepository) List(ctx context.Context, f model.ListFilter) ([]model.Rule, int64, error) {
	var conds []string
	var args []any
	if f.Status != "" {
		args = append(args, f.Status)
		conds = append(conds, fmt.Sprintf("status = $%d", len(args)))
	}
	if f.RuleType != "" {
		args = append(args, f.RuleType)
		conds = append(conds, fmt.Sprintf("rule_type = $%d", len(args)))
	}
	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}

	var total int64
	if err := r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM tb_fraud_rules"+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count rules: %w", err)
	}

	args = append(args, f.Size, (f.Page-1)*f.Size)
	query := fmt.Sprintf("SELECT %s FROM tb_fraud_rules%s ORDER BY priority ASC, rule_id ASC LIMIT $%d OFFSET $%d",
		ruleColumns, where, len(args)-1, len(args))
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list rules: %w", err)
	}
	defer rows.Close()

	rules := make([]model.Rule, 0)
	for rows.Next() {
		rule, err := scanRule(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan rule: %w", err)
		}
		rules = append(rules, *rule)
	}
	return rules, total, rows.Err()
}
func (r *RuleRepository) GetByID(ctx context.Context, id int64) (*model.Rule, error) {
	rule, err := scanRule(r.pool.QueryRow(ctx,
		"SELECT "+ruleColumns+" FROM tb_fraud_rules WHERE rule_id = $1", id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get rule %d: %w", id, err)
	}
	return rule, nil
}

// Create inserts a rule and returns it as stored (including the generated id and created_at).
func (r *RuleRepository) Create(ctx context.Context, in model.RuleInput) (*model.Rule, error) {
	rule, err := scanRule(r.pool.QueryRow(ctx, `
		INSERT INTO tb_fraud_rules
			(rule_code, rule_name, description, rule_type, threshold_value, time_window_min,
			 action, priority, status, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING `+ruleColumns,
		in.RuleCode, in.RuleName, in.Description, in.RuleType, in.ThresholdValue, in.TimeWindowMin,
		in.Action, *in.Priority, *in.Status, in.Actor))
	if err != nil {
		if isUniqueViolation(err) {
			return nil, apperror.ErrDuplicate // becomes HTTP 409 / code 03
		}
		return nil, fmt.Errorf("insert rule: %w", err)
	}
	return rule, nil
}

// Update changes the mutable columns only. rule_code, created_by and created_at are
// deliberately NOT in the SET list, so they cannot be modified even by a bug elsewhere.
func (r *RuleRepository) Update(ctx context.Context, id int64, in model.RuleInput) (*model.Rule, error) {
	rule, err := scanRule(r.pool.QueryRow(ctx, `
		UPDATE tb_fraud_rules SET
			rule_name = $1, description = $2, rule_type = $3, threshold_value = $4,
			time_window_min = $5, action = $6, priority = $7, status = $8,
			updated_by = $9, updated_at = NOW()
		WHERE rule_id = $10
		RETURNING `+ruleColumns,
		in.RuleName, in.Description, in.RuleType, in.ThresholdValue,
		in.TimeWindowMin, in.Action, *in.Priority, *in.Status,
		in.Actor, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperror.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update rule %d: %w", id, err)
	}
	return rule, nil
}

// 23505 is PostgreSQL's unique_violation error code (here: duplicate rule_code).
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
