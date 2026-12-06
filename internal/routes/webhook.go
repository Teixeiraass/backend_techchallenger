package routes

import (
	"github.com/Teixeiraass/backend_techchallenger/internal/middleware"
	"github.com/gin-gonic/gin"
)

// WebhookHandler agrupa as rotas chamadas por sistemas externos. Elas não
// usam token de usuário: são protegidas pela chave de integração.
type WebhookHandler interface {
	NotificarDecisaoOrcamento(c *gin.Context)
}

func registerWebhookRoutes(v1 *gin.RouterGroup, chaveDeIntegracao string, h WebhookHandler) {
	webhooks := v1.Group("/webhooks")
	webhooks.Use(middleware.ChaveDeIntegracao(chaveDeIntegracao))
	webhooks.POST("/ordens-servico/:uuid/orcamento", h.NotificarDecisaoOrcamento)
}
