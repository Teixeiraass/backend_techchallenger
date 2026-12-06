package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestChaveDeIntegracao(t *testing.T) {
	gin.SetMode(gin.TestMode)

	testCases := []struct {
		name        string
		configurada string
		enviada     string
		status      int
		code        string
	}{
		{name: "chave certa", configurada: "segredo", enviada: "segredo", status: http.StatusOK},
		{name: "chave errada", configurada: "segredo", enviada: "outra", status: http.StatusUnauthorized, code: "CHAVE_DE_INTEGRACAO_INVALIDA"},
		{name: "prefixo da chave", configurada: "segredo", enviada: "segre", status: http.StatusUnauthorized, code: "CHAVE_DE_INTEGRACAO_INVALIDA"},
		{name: "sem chave", configurada: "segredo", status: http.StatusUnauthorized, code: "CHAVE_DE_INTEGRACAO_INVALIDA"},
		{name: "integração sem chave configurada fica desligada", enviada: "qualquer", status: http.StatusServiceUnavailable, code: "INTEGRACAO_DESATIVADA"},
		{name: "sem configuração e sem chave também não passa", status: http.StatusServiceUnavailable, code: "INTEGRACAO_DESATIVADA"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			router := gin.New()
			router.POST("/webhook", ChaveDeIntegracao(tc.configurada), func(ctx *gin.Context) {
				ctx.JSON(http.StatusOK, gin.H{})
			})

			request := httptest.NewRequest(http.MethodPost, "/webhook", nil)
			if tc.enviada != "" {
				request.Header.Set(CabecalhoChaveDeIntegracao, tc.enviada)
			}
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)

			require.Equal(t, tc.status, recorder.Code)
			if tc.code != "" {
				require.Contains(t, recorder.Body.String(), tc.code)
			}
		})
	}
}
