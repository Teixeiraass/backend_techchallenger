package routes

import (
	"github.com/Teixeiraass/backend_techchallenger/internal/middleware"
	"github.com/Teixeiraass/backend_techchallenger/token"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func Setup(tokenMaker token.Maker, usuarios middleware.LeitorDeUsuarios, handlers Handlers) *gin.Engine {
	router := gin.Default()

	registerSwaggerRoutes(router)
	registerV1Routes(router, tokenMaker, usuarios, handlers)

	return router
}

func registerSwaggerRoutes(router *gin.Engine) {
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}
