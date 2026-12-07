package middleware

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/Teixeiraass/backend_techchallenger/internal/readmodel"
	"github.com/Teixeiraass/backend_techchallenger/token"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	AuthorizationHeaderKey  = "authorization"
	AuthorizationTypeBearer = "bearer"
	AuthorizationPayloadKey = "authorization_payload"
	CurrentUserKey          = "current_user"

	PapelAdministrador = "ADMINISTRADOR"
	PapelAtendente     = "ATENDENTE"
	PapelMecanico      = "MECANICO"
)

// LeitorDeUsuarios é o que a autenticação precisa da aplicação: achar o dono
// do token. O caso de uso de usuários (service.UsuarioService) o satisfaz.
type LeitorDeUsuarios interface {
	BuscarUsuario(ctx context.Context, usuarioUUID uuid.UUID) (readmodel.Usuario, error)
}

// Auth valida o token Bearer, confere se o usuário ainda existe e está ativo
// e o deixa no contexto para o RequireRole e os handlers.
func Auth(tokenMaker token.Maker, usuarios LeitorDeUsuarios) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authorizationHeader := ctx.GetHeader(AuthorizationHeaderKey)
		if len(authorizationHeader) == 0 {
			err := errors.New("authorization header is not provided")
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse(err))
			return
		}
		fields := strings.Fields(authorizationHeader)
		if len(fields) < 2 {
			err := errors.New("invalid authorization header format")
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse(err))
			return
		}

		authorizationType := strings.ToLower(fields[0])
		if authorizationType != AuthorizationTypeBearer {
			err := fmt.Errorf("unsupported authorization type %s", authorizationType)
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse(err))
			return
		}

		accessToken := fields[1]
		payload, err := tokenMaker.VerifyToken(accessToken)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse(err))
			return
		}

		usuario, err := usuarios.BuscarUsuario(ctx.Request.Context(), payload.UserUUID)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, errorResponse(errors.New("user not found")))
			return
		}

		if !usuario.Ativo {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "usuário inativo",
				"code":  "USUARIO_INATIVO",
			})
			return
		}

		ctx.Set(AuthorizationPayloadKey, payload)
		ctx.Set(CurrentUserKey, usuario)
		ctx.Next()
	}
}

// RequireRole exige que o usuário autenticado (já carregado pelo Auth, que
// roda antes na mesma cadeia) tenha um dos papéis informados. O
// administrador sempre passa.
func RequireRole(papeis ...string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		value, exists := ctx.Get(CurrentUserKey)
		if !exists {
			ctx.AbortWithStatusJSON(http.StatusForbidden, errorResponse(errors.New("forbidden")))
			return
		}

		usuario, ok := value.(readmodel.Usuario)
		if !ok {
			ctx.AbortWithStatusJSON(http.StatusForbidden, errorResponse(errors.New("forbidden")))
			return
		}

		if usuario.Papel == PapelAdministrador {
			ctx.Next()
			return
		}
		for _, papel := range papeis {
			if usuario.Papel == papel {
				ctx.Next()
				return
			}
		}

		ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error": "o seu papel não tem permissão para esta operação",
			"code":  "PAPEL_SEM_PERMISSAO",
		})
	}
}

func errorResponse(err error) gin.H {
	return gin.H{"error": err.Error()}
}
