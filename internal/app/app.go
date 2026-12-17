package app

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"tb_fraud_rules/internal/handler"
	"tb_fraud_rules/internal/repository"
	"tb_fraud_rules/internal/router"
	"tb_fraud_rules/internal/service"
)

// New connects repository -> service -> handler -> router and returns the ready router.
func New(pool *pgxpool.Pool) *gin.Engine {
	repo := repository.NewRuleRepository(pool)
	svc := service.NewRuleService(repo)
	h := handler.NewRuleHandler(svc)
	return router.New(h)
}
