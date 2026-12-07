package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/Teixeiraass/backend_techchallenger/internal/domain/cliente"
	"github.com/Teixeiraass/backend_techchallenger/internal/domain/ordemservico"
	"github.com/Teixeiraass/backend_techchallenger/internal/domain/veiculo"
	"github.com/Teixeiraass/backend_techchallenger/internal/dto"
	"github.com/Teixeiraass/backend_techchallenger/internal/readmodel"
	"github.com/Teixeiraass/backend_techchallenger/internal/service"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// Abertura da OS com os dados completos do cliente e do veículo: quem ainda
// não existe é cadastrado na mesma transação; quem já existe é reaproveitado.

const (
	cpfNovo   = "529.982.247-25"
	cpfNumero = "52998224725"
)

func dadosCliente() *dto.ClienteDaOSRequest {
	return &dto.ClienteDaOSRequest{Nome: " Maria Silva ", Documento: cpfNovo, Email: "maria@email.com", Telefone: "11999990000"}
}

func dadosVeiculo() *dto.VeiculoDaOSRequest {
	return &dto.VeiculoDaOSRequest{Placa: "abc-1d23", Marca: " Volkswagen ", Modelo: " Gol ", Ano: 2019}
}

// respostaDaOS prepara a leitura da OS recém-salva para montar a resposta.
func (a *fxApp) respostaDaOS(salvos *[]ordemservico.OrdemServico, dono readmodel.Cliente, v readmodel.Veiculo) {
	a.osRepo.EXPECT().Carregar(gomock.Any(), gomock.Any()).
		DoAndReturn(func(context.Context, uuid.UUID) (*ordemservico.OrdemServico, error) {
			os := (*salvos)[0]
			return &os, nil
		})
	a.catalogo.EXPECT().ClientePorID(gomock.Any(), dono.ID).Return(dono, nil)
	a.catalogo.EXPECT().VeiculoPorID(gomock.Any(), v.ID).Return(v, nil)
	a.catalogo.EXPECT().HistoricoDaOS(gomock.Any(), gomock.Any()).Return(nil, nil)
}

func TestAbrirOrdemServicoCadastraClienteEVeiculoNovos(t *testing.T) {
	ctx := context.Background()
	a := novaApp(t)
	salvos := a.salva()
	novoDono := readmodel.Cliente{ID: 901, UUID: uuid.New(), Nome: "Maria Silva", Documento: cpfNumero, TipoDocumento: "CPF"}
	novoVeiculo := readmodel.Veiculo{ID: 902, UUID: uuid.New(), ClienteID: novoDono.ID, Placa: "ABC1D23"}

	a.catalogo.EXPECT().ClientePorDocumento(gomock.Any(), cpfNumero).Return(readmodel.Cliente{}, service.ErrClienteNaoEncontrado)
	a.clientesTx.EXPECT().Criar(gomock.Any(), service.NovoCliente{
		Nome: "Maria Silva", Documento: cpfNumero, TipoDocumento: "CPF", Email: "maria@email.com", Telefone: "11999990000",
	}).Return(novoDono, nil)
	a.catalogo.EXPECT().VeiculoPorPlaca(gomock.Any(), "ABC1D23").Return(readmodel.Veiculo{}, service.ErrVeiculoNaoEncontrado)
	a.veiculosTx.EXPECT().Criar(gomock.Any(), service.NovoVeiculo{
		ClienteID: novoDono.ID, Placa: "ABC1D23", Marca: "Volkswagen", Modelo: "Gol", Ano: 2019,
	}).Return(novoVeiculo, nil)
	a.respostaDaOS(salvos, novoDono, novoVeiculo)

	rsp, err := a.svc.AbrirOrdemServico(ctx, dto.AbrirOrdemServicoRequest{
		Cliente: dadosCliente(), Veiculo: dadosVeiculo(), DescricaoProblema: "Barulho",
	}, 7)
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, rsp.Uuid, "a resposta traz a identificação única da OS")
	require.Equal(t, string(ordemservico.StatusRecebida), rsp.Status)

	salva := (*salvos)[0]
	require.Equal(t, novoDono.ID, salva.ClienteID)
	require.Equal(t, novoVeiculo.ID, salva.VeiculoID)
	// Cliente, veículo e OS são gravados juntos ou desfeitos juntos.
	require.Equal(t, 1, a.transacoes)
}

func TestAbrirOrdemServicoReaproveitaCadastroExistente(t *testing.T) {
	ctx := context.Background()
	a := novaApp(t)
	salvos := a.salva()

	// Cliente e veículo já existem: nada é criado nem alterado, mesmo com os
	// dados completos no pedido (os mocks de cadastro não esperam chamada).
	a.catalogo.EXPECT().ClientePorDocumento(gomock.Any(), cpfNumero).Return(a.cliente, nil)
	a.catalogo.EXPECT().VeiculoPorPlaca(gomock.Any(), "ABC1D23").Return(a.veiculo, nil)
	a.respostaDaOS(salvos, a.cliente, a.veiculo)

	_, err := a.svc.AbrirOrdemServico(ctx, dto.AbrirOrdemServicoRequest{Cliente: dadosCliente(), Veiculo: dadosVeiculo()}, 7)
	require.NoError(t, err)
	require.Equal(t, a.cliente.ID, (*salvos)[0].ClienteID)
}

func TestAbrirOrdemServicoClienteExistenteComVeiculoNovo(t *testing.T) {
	ctx := context.Background()
	a := novaApp(t)
	salvos := a.salva()
	novoVeiculo := readmodel.Veiculo{ID: 902, UUID: uuid.New(), ClienteID: a.cliente.ID, Placa: "ABC1D23"}

	// Cliente apontado só pelo documento; veículo com os dados completos.
	a.catalogo.EXPECT().ClientePorDocumento(gomock.Any(), a.cliente.Documento).Return(a.cliente, nil)
	a.catalogo.EXPECT().VeiculoPorPlaca(gomock.Any(), "ABC1D23").Return(readmodel.Veiculo{}, service.ErrVeiculoNaoEncontrado)
	a.veiculosTx.EXPECT().Criar(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, novo service.NovoVeiculo) (readmodel.Veiculo, error) {
			require.Equal(t, a.cliente.ID, novo.ClienteID)
			return novoVeiculo, nil
		})
	a.respostaDaOS(salvos, a.cliente, novoVeiculo)

	_, err := a.svc.AbrirOrdemServico(ctx, dto.AbrirOrdemServicoRequest{Documento: a.cliente.Documento, Veiculo: dadosVeiculo()}, 7)
	require.NoError(t, err)
	require.Equal(t, novoVeiculo.ID, (*salvos)[0].VeiculoID)
}

func TestAbrirOrdemServicoComDadosCompletosErros(t *testing.T) {
	ctx := context.Background()

	t.Run("documento solto diferente do documento do cliente", func(t *testing.T) {
		a := novaApp(t)
		_, err := a.svc.AbrirOrdemServico(ctx, dto.AbrirOrdemServicoRequest{Documento: "111.444.777-35", Cliente: dadosCliente(), Veiculo: dadosVeiculo()}, 7)
		require.ErrorIs(t, err, service.ErrClienteDivergente)
	})
	t.Run("documento solto igual ao do cliente é aceito", func(t *testing.T) {
		a := novaApp(t)
		salvos := a.salva()
		a.catalogo.EXPECT().ClientePorDocumento(gomock.Any(), cpfNumero).Return(a.cliente, nil)
		a.catalogo.EXPECT().VeiculoPorPlaca(gomock.Any(), "ABC1D23").Return(a.veiculo, nil)
		a.respostaDaOS(salvos, a.cliente, a.veiculo)
		_, err := a.svc.AbrirOrdemServico(ctx, dto.AbrirOrdemServicoRequest{Documento: cpfNumero, Placa: "ABC-1D23", Cliente: dadosCliente(), Veiculo: dadosVeiculo()}, 7)
		require.NoError(t, err)
	})
	t.Run("placa solta diferente da placa do veículo", func(t *testing.T) {
		a := novaApp(t)
		_, err := a.svc.AbrirOrdemServico(ctx, dto.AbrirOrdemServicoRequest{Placa: "XYZ1234", Cliente: dadosCliente(), Veiculo: dadosVeiculo()}, 7)
		require.ErrorIs(t, err, service.ErrVeiculoDivergente)
	})
	t.Run("placa solta inválida junto dos dados do veículo", func(t *testing.T) {
		a := novaApp(t)
		_, err := a.svc.AbrirOrdemServico(ctx, dto.AbrirOrdemServicoRequest{Placa: "??", Cliente: dadosCliente(), Veiculo: dadosVeiculo()}, 7)
		require.ErrorIs(t, err, service.ErrVeiculoDivergente)
	})
	t.Run("documento inválido nos dados do cliente", func(t *testing.T) {
		a := novaApp(t)
		invalido := dadosCliente()
		invalido.Documento = "123"
		_, err := a.svc.AbrirOrdemServico(ctx, dto.AbrirOrdemServicoRequest{Cliente: invalido, Veiculo: dadosVeiculo()}, 7)
		require.ErrorIs(t, err, cliente.ErrDocumentoInvalido)
	})
	t.Run("placa inválida nos dados do veículo", func(t *testing.T) {
		a := novaApp(t)
		invalido := dadosVeiculo()
		invalido.Placa = "12345"
		_, err := a.svc.AbrirOrdemServico(ctx, dto.AbrirOrdemServicoRequest{Cliente: dadosCliente(), Veiculo: invalido}, 7)
		require.ErrorIs(t, err, veiculo.ErrPlacaInvalida)
	})
	t.Run("ano inválido só barra o veículo que seria cadastrado", func(t *testing.T) {
		a := novaApp(t)
		futuro := dadosVeiculo()
		futuro.Ano = int32(time.Now().Year() + 5)
		a.catalogo.EXPECT().ClientePorDocumento(gomock.Any(), cpfNumero).Return(a.cliente, nil)
		a.catalogo.EXPECT().VeiculoPorPlaca(gomock.Any(), "ABC1D23").Return(readmodel.Veiculo{}, service.ErrVeiculoNaoEncontrado)
		_, err := a.svc.AbrirOrdemServico(ctx, dto.AbrirOrdemServicoRequest{Cliente: dadosCliente(), Veiculo: futuro}, 7)
		require.ErrorIs(t, err, veiculo.ErrAnoInvalido)
	})
	t.Run("veículo já cadastrado para outro cliente", func(t *testing.T) {
		a := novaApp(t)
		deOutro := a.veiculo
		deOutro.ClienteID = a.cliente.ID + 1
		a.catalogo.EXPECT().ClientePorDocumento(gomock.Any(), cpfNumero).Return(a.cliente, nil)
		a.catalogo.EXPECT().VeiculoPorPlaca(gomock.Any(), "ABC1D23").Return(deOutro, nil)
		_, err := a.svc.AbrirOrdemServico(ctx, dto.AbrirOrdemServicoRequest{Cliente: dadosCliente(), Veiculo: dadosVeiculo()}, 7)
		require.ErrorIs(t, err, service.ErrVeiculoDeOutroCliente)
	})
	t.Run("falha ao cadastrar o cliente", func(t *testing.T) {
		a := novaApp(t)
		a.catalogo.EXPECT().ClientePorDocumento(gomock.Any(), cpfNumero).Return(readmodel.Cliente{}, service.ErrClienteNaoEncontrado)
		a.clientesTx.EXPECT().Criar(gomock.Any(), gomock.Any()).Return(readmodel.Cliente{}, service.ErrDocumentoDuplicado)
		_, err := a.svc.AbrirOrdemServico(ctx, dto.AbrirOrdemServicoRequest{Cliente: dadosCliente(), Veiculo: dadosVeiculo()}, 7)
		require.ErrorIs(t, err, service.ErrDocumentoDuplicado)
	})
	t.Run("falha ao cadastrar o veículo", func(t *testing.T) {
		a := novaApp(t)
		a.catalogo.EXPECT().ClientePorDocumento(gomock.Any(), cpfNumero).Return(a.cliente, nil)
		a.catalogo.EXPECT().VeiculoPorPlaca(gomock.Any(), "ABC1D23").Return(readmodel.Veiculo{}, service.ErrVeiculoNaoEncontrado)
		a.veiculosTx.EXPECT().Criar(gomock.Any(), gomock.Any()).Return(readmodel.Veiculo{}, service.ErrPlacaDuplicada)
		_, err := a.svc.AbrirOrdemServico(ctx, dto.AbrirOrdemServicoRequest{Cliente: dadosCliente(), Veiculo: dadosVeiculo()}, 7)
		require.ErrorIs(t, err, service.ErrPlacaDuplicada)
	})
	t.Run("falha da porta ao buscar o veículo não vira cadastro", func(t *testing.T) {
		a := novaApp(t)
		a.catalogo.EXPECT().ClientePorDocumento(gomock.Any(), cpfNumero).Return(a.cliente, nil)
		a.catalogo.EXPECT().VeiculoPorPlaca(gomock.Any(), "ABC1D23").Return(readmodel.Veiculo{}, errPorta)
		_, err := a.svc.AbrirOrdemServico(ctx, dto.AbrirOrdemServicoRequest{Cliente: dadosCliente(), Veiculo: dadosVeiculo()}, 7)
		require.ErrorIs(t, err, errPorta)
	})
}
