package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	mockdb "github.com/Teixeiraass/backend_techchallenger/db/mock"
	"github.com/Teixeiraass/backend_techchallenger/internal/dto"
	"github.com/Teixeiraass/backend_techchallenger/internal/middleware"
	"github.com/Teixeiraass/backend_techchallenger/util"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// chamarWebhook faz a chamada do sistema externo, com a chave de integração
// no cabeçalho (vazia = sem cabeçalho) e sem token de usuário.
func chamarWebhook(t *testing.T, server *Server, osUUID string, chave string, body any) *httptest.ResponseRecorder {
	t.Helper()
	request, err := http.NewRequest(http.MethodPost, "/api/v1/webhooks/ordens-servico/"+osUUID+"/orcamento", requestBody(t, body))
	require.NoError(t, err)
	if chave != "" {
		request.Header.Set(middleware.CabecalhoChaveDeIntegracao, chave)
	}
	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, request)
	return recorder
}

func TestWebhookDecisaoOrcamentoAPI(t *testing.T) {
	aprovado := gin_h{"decisao": "APROVADO", "origem": "portal-do-cliente"}

	t.Run("rejeição notificada devolve a OS para o diagnóstico", func(t *testing.T) {
		store := mockdb.NewMockStore(gomock.NewController(t))
		os := randomOS("AGUARDANDO_APROVACAO", "AGUARDANDO")
		stubOS(store, os, nil, nil)
		store.EXPECT().UpdateOrdemServicoEstado(gomock.Any(), gomock.Any()).AnyTimes().Return(os, nil)
		store.EXPECT().CreateHistoricoStatusOS(gomock.Any(), gomock.Any()).AnyTimes()

		recorder := chamarWebhook(t, newTestServer(t, store), os.Uuid.String(), chaveWebhookTeste, gin_h{"decisao": "RECUSADO"})
		require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
		var rsp dto.OrdemServicoResponse
		require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &rsp))
		require.Equal(t, os.Uuid, rsp.Uuid)
	})

	// Nos casos abaixo o mock do banco não espera chamada nenhuma: a
	// requisição é barrada antes de chegar ao caso de uso.
	recusadas := []struct {
		name   string
		osUUID string
		chave  string
		body   any
		status int
		code   string
	}{
		{name: "sem chave", osUUID: uuid.NewString(), body: aprovado, status: http.StatusUnauthorized, code: "CHAVE_DE_INTEGRACAO_INVALIDA"},
		{name: "chave errada", osUUID: uuid.NewString(), chave: "outra", body: aprovado, status: http.StatusUnauthorized, code: "CHAVE_DE_INTEGRACAO_INVALIDA"},
		{name: "decisão desconhecida", osUUID: uuid.NewString(), chave: chaveWebhookTeste, body: gin_h{"decisao": "TALVEZ"}, status: http.StatusBadRequest, code: "REQUISICAO_INVALIDA"},
		{name: "sem decisão", osUUID: uuid.NewString(), chave: chaveWebhookTeste, body: gin_h{}, status: http.StatusBadRequest, code: "REQUISICAO_INVALIDA"},
		{name: "uuid malformado", osUUID: "abc", chave: chaveWebhookTeste, body: aprovado, status: http.StatusBadRequest, code: "UUID_INVALIDO"},
	}
	for _, tc := range recusadas {
		t.Run(tc.name, func(t *testing.T) {
			store := mockdb.NewMockStore(gomock.NewController(t))
			recorder := chamarWebhook(t, newTestServer(t, store), tc.osUUID, tc.chave, tc.body)
			require.Equal(t, tc.status, recorder.Code, recorder.Body.String())
			require.Contains(t, recorder.Body.String(), tc.code)
		})
	}

	t.Run("token de usuário não substitui a chave de integração", func(t *testing.T) {
		store := mockdb.NewMockStore(gomock.NewController(t))
		server := newTestServer(t, store)
		request, err := http.NewRequest(http.MethodPost, "/api/v1/webhooks/ordens-servico/"+uuid.NewString()+"/orcamento", requestBody(t, aprovado))
		require.NoError(t, err)
		addAuth(t, request, server, papelAdmin)
		recorder := httptest.NewRecorder()
		server.router.ServeHTTP(recorder, request)
		require.Equal(t, http.StatusUnauthorized, recorder.Code)
	})

	t.Run("sem chave configurada o webhook fica desligado", func(t *testing.T) {
		store := mockdb.NewMockStore(gomock.NewController(t))
		server := newTestServerComConfig(t, store, util.Config{TokenSymmetricKey: util.RandomString(32), AccessTokenDuration: time.Minute})
		recorder := chamarWebhook(t, server, uuid.NewString(), "qualquer", aprovado)
		require.Equal(t, http.StatusServiceUnavailable, recorder.Code)
		require.Contains(t, recorder.Body.String(), "INTEGRACAO_DESATIVADA")
	})
}
