package routes

import (
	"github.com/Teixeiraass/backend_techchallenger/internal/middleware"
	"github.com/gin-gonic/gin"
)

func registerV1Routes(router *gin.Engine, acesso Acesso, handlers Handlers) {
	v1 := router.Group(V1Prefix)

	registerHelperRoutes(v1, handlers)
	registerUsuarioRoutes(v1, handlers)
	registerAcompanhamentoRoutes(v1, handlers)
	registerWebhookRoutes(v1, acesso.ChaveDeIntegracao, handlers)

	authRoutes := v1.Group("/")
	authRoutes.Use(middleware.Auth(acesso.TokenMaker, acesso.Usuarios))
	registerAuthUsuarioRoutes(authRoutes, handlers)
	registerClienteRoutes(authRoutes, handlers)
	registerVeiculoRoutes(authRoutes, handlers)
	registerServicoRoutes(authRoutes, handlers)
	registerPecaRoutes(authRoutes, handlers)
	registerOrdemServicoRoutes(authRoutes, handlers)
}

// Atalhos dos papéis usados nas rotas. O administrador passa em todas.
var (
	somenteAdmin     = middleware.RequireRole()
	atendimento      = middleware.RequireRole(middleware.PapelAtendente)
	oficina          = middleware.RequireRole(middleware.PapelMecanico)
	atendimentoEOfic = middleware.RequireRole(middleware.PapelAtendente, middleware.PapelMecanico)
)
