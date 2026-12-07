package integration

import (
	"net/http"
	"testing"

	"github.com/Teixeiraass/backend_techchallenger/util"
	"github.com/stretchr/testify/require"
)

// Do começo ao fim da OS, cada mudança de status manda um e-mail ao cliente.
func TestClienteRecebeEmailACadaMudancaDeStatus(t *testing.T) {
	c := prepararCenario(t, 5)
	email := util.RandomEmail()

	rsp := call(t, http.MethodPost, "/ordens-servico", c.atendente, map[string]any{
		"cliente":  map[string]any{"nome": "Cliente dos Avisos", "documento": util.RandomCPF(), "email": email},
		"veiculo":  map[string]any{"placa": util.RandomPlaca(), "marca": "Fiat", "modelo": "Uno", "ano": 2015},
		"servicos": []map[string]any{{"servico_uuid": c.servicoUuid}},
	})
	require.Equal(t, http.StatusCreated, rsp.Code, string(rsp.Body))
	var os osResponse
	rsp.decode(t, &os)
	base := "/ordens-servico/" + os.Uuid

	require.Equal(t, http.StatusOK, call(t, http.MethodPost, base+"/diagnostico", c.mecanico, nil).Code)
	require.Equal(t, http.StatusOK, call(t, http.MethodPost, base+"/orcamento/enviar", c.mecanico, nil).Code)
	require.Equal(t, http.StatusOK, notificarOrcamento(t, os.Uuid, chaveWebhook, "APROVADO").Code)
	require.Equal(t, http.StatusOK, call(t, http.MethodPost, base+"/finalizar", c.mecanico, nil).Code)
	require.Equal(t, http.StatusOK, call(t, http.MethodPost, base+"/entregar", c.atendente, nil).Code)

	require.Equal(t, []string{
		"Sua ordem de serviço agora está: Recebida",
		"Sua ordem de serviço agora está: Em diagnóstico",
		"Orçamento disponível para aprovação", // Aguardando aprovação
		"Sua ordem de serviço agora está: Em execução",
		"Seu veículo está pronto", // Finalizada
		"Sua ordem de serviço agora está: Entregue",
	}, testEmails.assuntosPara(email))
}

// A recusa do orçamento devolve a OS para o diagnóstico e o cliente é avisado.
func TestClienteRecebeEmailNaRecusaDoOrcamento(t *testing.T) {
	c := prepararCenario(t, 5)
	email := util.RandomEmail()

	rsp := call(t, http.MethodPost, "/ordens-servico", c.atendente, map[string]any{
		"cliente":  map[string]any{"nome": "Cliente dos Avisos", "documento": util.RandomCPF(), "email": email},
		"veiculo":  map[string]any{"placa": util.RandomPlaca(), "marca": "Fiat", "modelo": "Uno", "ano": 2015},
		"servicos": []map[string]any{{"servico_uuid": c.servicoUuid}},
	})
	require.Equal(t, http.StatusCreated, rsp.Code, string(rsp.Body))
	var os osResponse
	rsp.decode(t, &os)
	base := "/ordens-servico/" + os.Uuid

	require.Equal(t, http.StatusOK, call(t, http.MethodPost, base+"/diagnostico", c.mecanico, nil).Code)
	require.Equal(t, http.StatusOK, call(t, http.MethodPost, base+"/orcamento/enviar", c.mecanico, nil).Code)
	require.Equal(t, http.StatusOK, notificarOrcamento(t, os.Uuid, chaveWebhook, "RECUSADO").Code)

	assuntos := testEmails.assuntosPara(email)
	require.Len(t, assuntos, 4)
	require.Equal(t, "Sua ordem de serviço agora está: Em diagnóstico", assuntos[3])
}
