package integration

import (
	"net/http"
	"testing"

	"github.com/Teixeiraass/backend_techchallenger/util"
	"github.com/stretchr/testify/require"
)

// Abertura da OS com os dados completos: cliente e veículo que ainda não
// existem são cadastrados junto com a OS, numa transação só.
func TestAberturaDeOSCadastraClienteEVeiculo(t *testing.T) {
	c := prepararCenario(t, 10)
	documento := util.RandomCPF()
	placa := util.RandomPlaca()
	pedido := map[string]any{
		"cliente":            map[string]any{"nome": "Cliente Novo", "documento": documento, "email": util.RandomEmail(), "telefone": "11999990000"},
		"veiculo":            map[string]any{"placa": placa, "marca": "Fiat", "modelo": "Uno", "ano": 2015},
		"descricao_problema": "Não liga",
		"servicos":           []map[string]any{{"servico_uuid": c.servicoUuid}},
	}

	rsp := call(t, http.MethodPost, "/ordens-servico", c.atendente, pedido)
	require.Equal(t, http.StatusCreated, rsp.Code, string(rsp.Body))
	var os osResponse
	rsp.decode(t, &os)
	require.NotEmpty(t, os.Uuid, "a resposta traz a identificação única da OS")
	require.Equal(t, "RECEBIDA", os.Status)

	// O cliente e o veículo passaram a existir no cadastro.
	rsp = call(t, http.MethodGet, "/clientes/documento/"+documento, c.atendente, nil)
	require.Equal(t, http.StatusOK, rsp.Code, string(rsp.Body))
	var cliente clienteResponse
	rsp.decode(t, &cliente)

	rsp = call(t, http.MethodGet, "/veiculos?cliente_uuid="+cliente.Uuid, c.atendente, nil)
	require.Equal(t, http.StatusOK, rsp.Code)
	var veiculos []struct {
		Placa string `json:"placa"`
	}
	rsp.decode(t, &veiculos)
	require.Len(t, veiculos, 1)
	require.Equal(t, placa, veiculos[0].Placa)

	// O cliente consulta o andamento com o CPF recém-cadastrado.
	rsp = call(t, http.MethodGet, "/ordens-servico/"+os.Uuid+"/andamento?documento="+documento, "", nil)
	require.Equal(t, http.StatusOK, rsp.Code)

	// Abrir outra OS com os mesmos dados reaproveita o cadastro, sem duplicar.
	rsp = call(t, http.MethodPost, "/ordens-servico", c.atendente, pedido)
	require.Equal(t, http.StatusCreated, rsp.Code, string(rsp.Body))
	rsp = call(t, http.MethodGet, "/veiculos?cliente_uuid="+cliente.Uuid, c.atendente, nil)
	rsp.decode(t, &veiculos)
	require.Len(t, veiculos, 1)
}

// Se a OS não puder ser aberta, o cliente e o veículo cadastrados no mesmo
// pedido também não ficam gravados.
func TestAberturaDeOSDesfazCadastroQuandoFalha(t *testing.T) {
	c := prepararCenario(t, 10)
	documento := util.RandomCPF()

	rsp := call(t, http.MethodPost, "/ordens-servico", c.atendente, map[string]any{
		"cliente":  map[string]any{"nome": "Cliente Novo", "documento": documento, "email": util.RandomEmail()},
		"veiculo":  map[string]any{"placa": util.RandomPlaca(), "marca": "Fiat", "modelo": "Uno", "ano": 2015},
		"servicos": []map[string]any{{"servico_uuid": "00000000-0000-4000-8000-000000000000"}},
	})
	require.Equal(t, http.StatusNotFound, rsp.Code, string(rsp.Body))
	require.Contains(t, string(rsp.Body), "SERVICO_NAO_ENCONTRADO")

	rsp = call(t, http.MethodGet, "/clientes/documento/"+documento, c.atendente, nil)
	require.Equal(t, http.StatusNotFound, rsp.Code, "o cadastro do cliente foi desfeito com a transação")
}

func TestAberturaDeOSValidaOsDadosCompletos(t *testing.T) {
	c := prepararCenario(t, 10)

	// Sem documento e sem os dados do cliente.
	rsp := call(t, http.MethodPost, "/ordens-servico", c.atendente, map[string]any{"placa": c.placa})
	require.Equal(t, http.StatusBadRequest, rsp.Code)

	// Dados do cliente incompletos (sem e-mail).
	rsp = call(t, http.MethodPost, "/ordens-servico", c.atendente, map[string]any{
		"cliente": map[string]any{"nome": "Sem e-mail", "documento": util.RandomCPF()},
		"placa":   c.placa,
	})
	require.Equal(t, http.StatusBadRequest, rsp.Code)

	// Veículo que já pertence a outro cliente.
	rsp = call(t, http.MethodPost, "/ordens-servico", c.atendente, map[string]any{
		"cliente": map[string]any{"nome": "Outro", "documento": util.RandomCPF(), "email": util.RandomEmail()},
		"placa":   c.placa,
	})
	require.Equal(t, http.StatusConflict, rsp.Code, string(rsp.Body))
	require.Contains(t, string(rsp.Body), "VEICULO_DE_OUTRO_CLIENTE")
}
