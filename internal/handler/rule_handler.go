package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"tb_fraud_rules/internal/apperror"
	"tb_fraud_rules/internal/model"
	"tb_fraud_rules/internal/service"
)

type createRequest struct {
	RuleCode       string   `json:"rule_code"`
	RuleName       string   `json:"rule_name"`
	Description    *string  `json:"description"`
	RuleType       string   `json:"rule_type"`
	ThresholdValue *float64 `json:"threshold_value"`
	TimeWindowMin  *int     `json:"time_window_min"`
	Action         string   `json:"action"`
	Priority       *int     `json:"priority"`
	Status         *string  `json:"status"`
	CreatedBy      string   `json:"created_by"`
}

type updateRequest struct {
	// Accepted only so a client can send the whole object back unchanged;
	// the service rejects the request if either value differs from the stored one.
	RuleCode  *string `json:"rule_code"`
	CreatedBy *string `json:"created_by"`

	RuleName       string   `json:"rule_name"`
	Description    *string  `json:"description"`
	RuleType       string   `json:"rule_type"`
	ThresholdValue *float64 `json:"threshold_value"`
	TimeWindowMin  *int     `json:"time_window_min"`
	Action         string   `json:"action"`
	Priority       *int     `json:"priority"`
	Status         *string  `json:"status"`
	UpdatedBy      string   `json:"updated_by"`
}

type RuleHandler struct{ svc *service.RuleService }

func NewRuleHandler(svc *service.RuleService) *RuleHandler { return &RuleHandler{svc: svc} }

func (h *RuleHandler) List(c *gin.Context) {
	page, err1 := optionalInt(c.Query("page"))
	size, err2 := optionalInt(c.Query("size"))
	if err1 != nil || err2 != nil {
		writeError(c, apperror.InvalidInput("page and size must be integers"))
		return
	}
	rules, total, err := h.svc.List(c.Request.Context(), model.ListFilter{
		Status:   c.Query("status"),
		RuleType: c.Query("rule_type"),
		Page:     page,
		Size:     size,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	// The service applies defaults and caps; repeat them so the response shows the real values.
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = service.DefaultPageSize
	}
	if size > service.MaxPageSize {
		size = service.MaxPageSize
	}
	c.JSON(http.StatusOK, gin.H{
		"code":       "00",
		"message":    "Success",
		"data":       rules,
		"pagination": gin.H{"page": page, "size": size, "total": total},
	})
}

func optionalInt(s string) (int, error) {
	if s == "" {
		return 0, nil
	}
	return strconv.Atoi(s)
}

func (h *RuleHandler) Get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	rule, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	writeOK(c, http.StatusOK, rule)
}

func parseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(c, apperror.InvalidInput("id must be a positive integer"))
		return 0, false
	}
	return id, true
}

func writeOK(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{"code": "00", "message": "Success", "data": data})
}

// writeError maps any error to the standard envelope. Unknown errors are logged on the
// server and returned as a generic 500 / code 99, so nothing internal leaks to the client.
func writeError(c *gin.Context, err error) {
	var appErr *apperror.Error
	if !errors.As(err, &appErr) {
		log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		appErr = apperror.Internal
	}
	c.AbortWithStatusJSON(appErr.HTTPStatus, gin.H{"code": appErr.Code, "message": appErr.Message, "data": nil})
}

// Recovery turns a panic into the standard 500 response (never a stack trace).
func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		log.Printf("PANIC %s %s: %v", c.Request.Method, c.Request.URL.Path, recovered)
		writeError(c, apperror.Internal)
	})
}

func (h *RuleHandler) Create(c *gin.Context) {
	var req createRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, apperror.InvalidInput("Invalid JSON body: check field names and types"))
		return
	}
	rule, err := h.svc.Create(c.Request.Context(), model.RuleInput{
		RuleCode:       req.RuleCode,
		RuleName:       req.RuleName,
		Description:    req.Description,
		RuleType:       req.RuleType,
		ThresholdValue: req.ThresholdValue,
		TimeWindowMin:  req.TimeWindowMin,
		Action:         req.Action,
		Priority:       req.Priority,
		Status:         req.Status,
		Actor:          req.CreatedBy,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	writeOK(c, http.StatusCreated, rule) // 201
}

func (h *RuleHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req updateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, apperror.InvalidInput("Invalid JSON body: check field names and types"))
		return
	}
	rule, err := h.svc.Update(c.Request.Context(), id, model.RuleInput{
		RuleName:       req.RuleName,
		Description:    req.Description,
		RuleType:       req.RuleType,
		ThresholdValue: req.ThresholdValue,
		TimeWindowMin:  req.TimeWindowMin,
		Action:         req.Action,
		Priority:       req.Priority,
		Status:         req.Status,
		Actor:          req.UpdatedBy,
	}, req.RuleCode, req.CreatedBy)
	if err != nil {
		writeError(c, err)
		return
	}
	writeOK(c, http.StatusOK, rule)
}
