package router

import (
	"net/http"
	"tb_fraud_rules/internal/handler"

	"github.com/gin-gonic/gin"
)

func New(rules *handler.RuleHandler) *gin.Engine {

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Logger(), handler.Recovery())

	// r.NoRoute(handler.NoRoute);
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api/fraud-rules")
	api.GET("", rules.List)
	api.GET("/:id", rules.Get)
	api.POST("", rules.Create)
	api.PUT("/:id", rules.Update)

	return r
}
