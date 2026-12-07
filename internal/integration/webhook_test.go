package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

// notificarOrcamento faz o papel do sistema externo: chama o webhook com a
// chave de integração, sem token de usuário e sem CPF/CNPJ.
func notificarOrcamento(t *testing.T, osUUID, chave, decisao string) apiResponse {
	t.Helper()
	corpo, err := json.Marshal(map[string]string{"decisao": decisao, "origem": "portal-do-cliente"})
	require.NoError(t, err)

	request, err := http.NewRequest(http.MethodPost, "/api/v1/webhooks/ordens-servico/"+osUUID+"/orcamento", bytes.NewReader(corpo))
	require.NoError(t, err)
	request.Header.Set("Content-Type", "application/json")
	if chave != "" {
		request.Header.Set("X-Webhook-Token", chave)
	}
	recorder := httptest.NewRecorder()
	testRouter.ServeHTTP(recorder, request)
	return apiResponse{Code: recorder.Code, Body: recorder.Body.Bytes()}
}

func osAguardandoAprovacao(t *testing.T, c cenario) osResponse {
	os := abrirOS(t, c, 2)
	base := "/ordens-servico/" + os.Uuid
	require.Equal(t, http.StatusOK, call(t, http.MethodPost, base+"/diagnostico", c.mecanico, nil).Code)
	require.Equal(t, http.StatusOK, call(t, http.MethodPost, base+"/orcamento/enviar", c.mecanico, nil).Code)
	return os
}

func TestWebhookAprovaOrcamentoEIniciaExecucao(t *testing.T) {
	c := prepararCenario(t, 5)
	os := osAguardandoAprovacao(t, c)

	// Sem a chave certa nada muda.
	require.Equal(t, http.StatusUnauthorized, notificarOrcamento(t, os.Uuid, "", "APROVADO").Code)
	require.Equal(t, http.StatusUnauthorized, notificarOrcamento(t, os.Uuid, "chave-errada", "APROVADO").Code)
	require.Equal(t, int32(5), saldoPeca(t, c))

	rsp := notificarOrcamento(t, os.Uuid, chaveWebhook, "APROVADO")
	require.Equal(t, http.StatusOK, rsp.Code, string(rsp.Body))
	rsp.decode(t, &os)
	require.Equal(t, "EM_EXECUCAO", os.Status)
	require.Equal(t, "APROVADO", os.Orcamento.Status)
	require.Equal(t, int32(3), saldoPeca(t, c), "a aprovação baixou as 2 peças do orçamento")

	observacoes := make([]string, 0, len(os.Historico))
	for _, h := range os.Historico {
		observacoes = append(observacoes, h.Observacao)
	}
	require.Contains(t, observacoes, "Orçamento aprovado pelo cliente, notificado por portal-do-cliente")

	// O sistema externo reenviou a notificação: 200, sem baixar estoque de novo.
	rsp = notificarOrcamento(t, os.Uuid, chaveWebhook, "APROVADO")
	require.Equal(t, http.StatusOK, rsp.Code, string(rsp.Body))
	rsp.decode(t, &os)
	require.Equal(t, "Orçamento já aprovado", os.Aviso)
	require.Equal(t, int32(3), saldoPeca(t, c))

	// Recusar depois de aprovado não é aceito.
	require.Equal(t, http.StatusConflict, notificarOrcamento(t, os.Uuid, chaveWebhook, "RECUSADO").Code)
}

func TestWebhookRecusaOrcamento(t *testing.T) {
	c := prepararCenario(t, 5)
	os := osAguardandoAprovacao(t, c)

	rsp := notificarOrcamento(t, os.Uuid, chaveWebhook, "RECUSADO")
	require.Equal(t, http.StatusOK, rsp.Code, string(rsp.Body))
	rsp.decode(t, &os)
	require.Equal(t, "EM_DIAGNOSTICO", os.Status)
	require.Equal(t, "REJEITADO", os.Orcamento.Status)
	require.Equal(t, int32(5), saldoPeca(t, c), "recusa não mexe no estoque")
}

func TestWebhookValidaANotificacao(t *testing.T) {
	c := prepararCenario(t, 5)

	// OS que ainda não tem orçamento enviado.
	os := abrirOS(t, c, 1)
	require.Equal(t, http.StatusConflict, notificarOrcamento(t, os.Uuid, chaveWebhook, "APROVADO").Code)

	require.Equal(t, http.StatusNotFound, notificarOrcamento(t, "00000000-0000-4000-8000-000000000000", chaveWebhook, "APROVADO").Code)
	require.Equal(t, http.StatusBadRequest, notificarOrcamento(t, os.Uuid, chaveWebhook, "TALVEZ").Code)
}
