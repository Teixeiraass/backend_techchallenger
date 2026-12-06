package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CabecalhoChaveDeIntegracao é o cabeçalho em que o sistema externo manda a
// chave combinada com a oficina.
const CabecalhoChaveDeIntegracao = "X-Webhook-Token"

// ChaveDeIntegracao protege as rotas chamadas por sistemas externos
// (webhooks), que não têm usuário nem token Bearer: só passa quem mandar a
// chave configurada. Sem chave configurada a rota fica desligada, em vez de
// aberta.
func ChaveDeIntegracao(chave string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if chave == "" {
			ctx.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"error": "integração não configurada",
				"code":  "INTEGRACAO_DESATIVADA",
			})
			return
		}

		recebida := ctx.GetHeader(CabecalhoChaveDeIntegracao)
		// Comparação em tempo constante: não revela, pelo tempo de resposta,
		// quantos caracteres da chave estão certos.
		if subtle.ConstantTimeCompare([]byte(recebida), []byte(chave)) != 1 {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "chave de integração ausente ou inválida",
				"code":  "CHAVE_DE_INTEGRACAO_INVALIDA",
			})
			return
		}
		ctx.Next()
	}
}
