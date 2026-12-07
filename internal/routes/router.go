package routes

import (
	"github.com/Teixeiraass/backend_techchallenger/internal/middleware"
	"github.com/Teixeiraass/backend_techchallenger/token"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// Acesso reúne o que as rotas precisam para autenticar quem chama: o token
// Bearer dos usuários internos e a chave dos sistemas externos (webhooks).
type Acesso struct {
	TokenMaker        token.Maker
	Usuarios          middleware.LeitorDeUsuarios
	ChaveDeIntegracao string
}

func Setup(acesso Acesso, handlers Handlers) *gin.Engine {
	router := gin.Default()

	registerSwaggerRoutes(router)
	registerV1Routes(router, acesso, handlers)

	return router
}

func registerSwaggerRoutes(router *gin.Engine) {
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}
