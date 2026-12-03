package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Teixeiraass/backend_techchallenger/internal/domain/cliente"
	"github.com/Teixeiraass/backend_techchallenger/internal/domain/veiculo"
	"github.com/Teixeiraass/backend_techchallenger/internal/dto"
	"github.com/Teixeiraass/backend_techchallenger/internal/readmodel"
	mockrepo "github.com/Teixeiraass/backend_techchallenger/internal/repository/mock"
	"github.com/Teixeiraass/backend_techchallenger/internal/service"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// Os casos de uso de cadastro e catálogo são testados contra os mocks das
// portas: nenhum teste daqui conhece tabela, SQL ou erro de driver. A
// tradução para o PostgreSQL é testada em internal/repository.

var errPorta = errors.New("falha na porta")

func fxCliente() readmodel.Cliente {
	return readmodel.Cliente{ID: 7, UUID: uuid.New(), Nome: "Maria", Documento: "52998224725", TipoDocumento: "CPF", Email: "m@x.com"}
}

// ---------------------------------------------------------------- clientes

func TestCriarCliente(t *testing.T) {
	ctx := context.Background()

	t.Run("normaliza o CPF antes de gravar", func(t *testing.T) {
		clientes := mockrepo.NewMockClienteRepositorio(gomock.NewController(t))
		clientes.EXPECT().Criar(ctx, service.NovoCliente{
			Nome: "Maria", Documento: "52998224725", TipoDocumento: "CPF", Email: "m@x.com", Telefone: "11",
		}).Return(fxCliente(), nil)

		c, err := service.NewClienteService(clientes).CriarCliente(ctx, dto.CriarClienteRequest{
			Nome: "Maria", Documento: "529.982.247-25", Email: "m@x.com", Telefone: "11",
		})
		require.NoError(t, err)
		require.Equal(t, "52998224725", c.Documento)
	})
	t.Run("identifica CNPJ", func(t *testing.T) {
		clientes := mockrepo.NewMockClienteRepositorio(gomock.NewController(t))
		clientes.EXPECT().Criar(ctx, gomock.Any()).
			DoAndReturn(func(_ context.Context, novo service.NovoCliente) (readmodel.Cliente, error) {
				require.Equal(t, "CNPJ", novo.TipoDocumento)
				require.Equal(t, "11222333000181", novo.Documento)
				return readmodel.Cliente{}, nil
			})
		_, err := service.NewClienteService(clientes).CriarCliente(ctx, dto.CriarClienteRequest{Nome: "X", Documento: "11.222.333/0001-81"})
		require.NoError(t, err)
	})
	t.Run("documento inválido não chega ao repositório", func(t *testing.T) {
		clientes := mockrepo.NewMockClienteRepositorio(gomock.NewController(t))
		_, err := service.NewClienteService(clientes).CriarCliente(ctx, dto.CriarClienteRequest{Documento: "12345678900"})
		require.ErrorIs(t, err, cliente.ErrDocumentoInvalido)
	})
	t.Run("devolve o erro da porta", func(t *testing.T) {
		clientes := mockrepo.NewMockClienteRepositorio(gomock.NewController(t))
		clientes.EXPECT().Criar(ctx, gomock.Any()).Return(readmodel.Cliente{}, service.ErrDocumentoDuplicado)
		_, err := service.NewClienteService(clientes).CriarCliente(ctx, dto.CriarClienteRequest{Documento: "529.982.247-25"})
		require.ErrorIs(t, err, service.ErrDocumentoDuplicado)
	})
}

func TestBuscarListarAtualizarRemoverCliente(t *testing.T) {
	ctx := context.Background()
	c := fxCliente()
	clientes := mockrepo.NewMockClienteRepositorio(gomock.NewController(t))
	svc := service.NewClienteService(clientes)

	clientes.EXPECT().PorUUID(ctx, c.UUID).Return(c, nil)
	got, err := svc.BuscarCliente(ctx, c.UUID)
	require.NoError(t, err)
	require.Equal(t, c.UUID, got.UUID)

	clientes.EXPECT().PorUUID(ctx, c.UUID).Return(readmodel.Cliente{}, service.ErrClienteNaoEncontrado)
	_, err = svc.BuscarCliente(ctx, c.UUID)
	require.ErrorIs(t, err, service.ErrClienteNaoEncontrado)

	// A busca aceita o documento com pontuação e consulta o número normalizado.
	clientes.EXPECT().PorDocumento(ctx, "52998224725").Return(c, nil)
	_, err = svc.BuscarClientePorDocumento(ctx, "529.982.247-25")
	require.NoError(t, err)

	_, err = svc.BuscarClientePorDocumento(ctx, "123")
	require.ErrorIs(t, err, cliente.ErrDocumentoInvalido)

	clientes.EXPECT().Listar(ctx, service.FiltroClientes{Busca: "ma", Pagina: service.Pagina{Limite: 20, Deslocamento: 20}}).
		Return([]readmodel.Cliente{c}, nil)
	lista, err := svc.ListarClientes(ctx, dto.ListClientesQuery{Busca: "ma", PaginacaoQuery: dto.PaginacaoQuery{Pagina: 2, Tamanho: 20}})
	require.NoError(t, err)
	require.Len(t, lista, 1)

	clientes.EXPECT().Atualizar(ctx, c.UUID, service.AlteracaoCliente{Nome: "Novo", Email: "n@x.com", Telefone: "1"}).Return(c, nil)
	_, err = svc.AtualizarCliente(ctx, c.UUID, dto.AtualizarClienteRequest{Nome: "Novo", Email: "n@x.com", Telefone: "1"})
	require.NoError(t, err)

	clientes.EXPECT().Remover(ctx, c.UUID).Return(nil)
	require.NoError(t, svc.RemoverCliente(ctx, c.UUID))

	clientes.EXPECT().Remover(ctx, c.UUID).Return(service.ErrClienteEmUso)
	require.ErrorIs(t, svc.RemoverCliente(ctx, c.UUID), service.ErrClienteEmUso)
}

// ---------------------------------------------------------------- veículos

type fxVeiculos struct {
	veiculos *mockrepo.MockVeiculoRepositorio
	clientes *mockrepo.MockClienteRepositorio
	svc      service.VeiculoService
}

func novoFxVeiculos(t *testing.T) fxVeiculos {
	ctrl := gomock.NewController(t)
	f := fxVeiculos{veiculos: mockrepo.NewMockVeiculoRepositorio(ctrl), clientes: mockrepo.NewMockClienteRepositorio(ctrl)}
	f.svc = service.NewVeiculoService(f.veiculos, f.clientes)
	return f
}

func TestCriarVeiculo(t *testing.T) {
	ctx := context.Background()
	dono := fxCliente()
	req := dto.CriarVeiculoRequest{ClienteUuid: dono.UUID, Placa: "abc-1d23", Marca: " VW ", Modelo: "Gol ", Ano: 2019}

	t.Run("normaliza a placa e liga o veículo ao dono", func(t *testing.T) {
		f := novoFxVeiculos(t)
		f.clientes.EXPECT().PorUUID(ctx, dono.UUID).Return(dono, nil)
		f.veiculos.EXPECT().Criar(ctx, service.NovoVeiculo{ClienteID: dono.ID, Placa: "ABC1D23", Marca: "VW", Modelo: "Gol", Ano: 2019}).
			Return(readmodel.Veiculo{Placa: "ABC1D23", ClienteID: dono.ID}, nil)

		v, err := f.svc.CriarVeiculo(ctx, req)
		require.NoError(t, err)
		require.Equal(t, "ABC1D23", v.Placa)
		require.Equal(t, dono.UUID, v.ClienteUUID)
	})
	t.Run("placa inválida", func(t *testing.T) {
		invalida := req
		invalida.Placa = "12345"
		_, err := novoFxVeiculos(t).svc.CriarVeiculo(ctx, invalida)
		require.ErrorIs(t, err, veiculo.ErrPlacaInvalida)
	})
	t.Run("ano no futuro", func(t *testing.T) {
		invalido := req
		invalido.Ano = int32(time.Now().Year() + 5)
		_, err := novoFxVeiculos(t).svc.CriarVeiculo(ctx, invalido)
		require.ErrorIs(t, err, veiculo.ErrAnoInvalido)
	})
	t.Run("dono não encontrado: nada é gravado", func(t *testing.T) {
		f := novoFxVeiculos(t)
		f.clientes.EXPECT().PorUUID(ctx, dono.UUID).Return(readmodel.Cliente{}, service.ErrClienteNaoEncontrado)
		_, err := f.svc.CriarVeiculo(ctx, req)
		require.ErrorIs(t, err, service.ErrClienteNaoEncontrado)
	})
	t.Run("devolve o erro da porta", func(t *testing.T) {
		f := novoFxVeiculos(t)
		f.clientes.EXPECT().PorUUID(ctx, dono.UUID).Return(dono, nil)
		f.veiculos.EXPECT().Criar(ctx, gomock.Any()).Return(readmodel.Veiculo{}, service.ErrPlacaDuplicada)
		_, err := f.svc.CriarVeiculo(ctx, req)
		require.ErrorIs(t, err, service.ErrPlacaDuplicada)
	})
}

func TestBuscarListarVeiculo(t *testing.T) {
	ctx := context.Background()
	dono := fxCliente()
	v := readmodel.Veiculo{ID: 1, UUID: uuid.New(), Placa: "ABC1D23", ClienteUUID: dono.UUID}
	f := novoFxVeiculos(t)

	f.veiculos.EXPECT().PorUUID(ctx, v.UUID).Return(v, nil)
	got, err := f.svc.BuscarVeiculo(ctx, v.UUID)
	require.NoError(t, err)
	require.Equal(t, dono.UUID, got.ClienteUUID)

	// Sem filtro: lista todos, na primeira página.
	f.veiculos.EXPECT().Listar(ctx, service.FiltroVeiculos{Pagina: service.Pagina{Limite: 20}}).Return([]readmodel.Veiculo{v}, nil)
	lista, err := f.svc.ListarVeiculos(ctx, dto.ListVeiculosQuery{})
	require.NoError(t, err)
	require.Len(t, lista, 1)

	// Filtro por cliente: resolve o UUID e filtra pelo id.
	f.clientes.EXPECT().PorUUID(ctx, dono.UUID).Return(dono, nil)
	f.veiculos.EXPECT().Listar(ctx, gomock.Any()).
		DoAndReturn(func(_ context.Context, filtro service.FiltroVeiculos) ([]readmodel.Veiculo, error) {
			require.NotNil(t, filtro.ClienteID)
			require.Equal(t, dono.ID, *filtro.ClienteID)
			return []readmodel.Veiculo{}, nil
		})
	lista, err = f.svc.ListarVeiculos(ctx, dto.ListVeiculosQuery{ClienteUuid: dono.UUID.String()})
	require.NoError(t, err)
	require.Empty(t, lista)

	// UUID malformado responde como cliente inexistente, sem consultar nada.
	_, err = f.svc.ListarVeiculos(ctx, dto.ListVeiculosQuery{ClienteUuid: "not-a-uuid"})
	require.ErrorIs(t, err, service.ErrClienteNaoEncontrado)

	f.clientes.EXPECT().PorUUID(ctx, dono.UUID).Return(readmodel.Cliente{}, service.ErrClienteNaoEncontrado)
	_, err = f.svc.ListarVeiculos(ctx, dto.ListVeiculosQuery{ClienteUuid: dono.UUID.String()})
	require.ErrorIs(t, err, service.ErrClienteNaoEncontrado)

	f.veiculos.EXPECT().Listar(ctx, gomock.Any()).Return(nil, errPorta)
	_, err = f.svc.ListarVeiculos(ctx, dto.ListVeiculosQuery{})
	require.ErrorIs(t, err, errPorta)
}

func TestAtualizarRemoverVeiculo(t *testing.T) {
	ctx := context.Background()
	dono := fxCliente()
	atual := readmodel.Veiculo{ID: 1, UUID: uuid.New(), Placa: "ABC1D23", ClienteUUID: dono.UUID}
	req := dto.AtualizarVeiculoRequest{Placa: "xyz1234", Marca: " Fiat", Modelo: "Uno ", Ano: 2010}

	t.Run("atualiza e mantém o dono", func(t *testing.T) {
		f := novoFxVeiculos(t)
		f.veiculos.EXPECT().PorUUID(ctx, atual.UUID).Return(atual, nil)
		f.veiculos.EXPECT().Atualizar(ctx, atual.UUID, service.AlteracaoVeiculo{Placa: "XYZ1234", Marca: "Fiat", Modelo: "Uno", Ano: 2010}).
			Return(readmodel.Veiculo{UUID: atual.UUID, Placa: "XYZ1234"}, nil)

		v, err := f.svc.AtualizarVeiculo(ctx, atual.UUID, req)
		require.NoError(t, err)
		require.Equal(t, "XYZ1234", v.Placa)
		require.Equal(t, dono.UUID, v.ClienteUUID)
	})
	t.Run("placa inválida", func(t *testing.T) {
		invalida := req
		invalida.Placa = "?"
		_, err := novoFxVeiculos(t).svc.AtualizarVeiculo(ctx, atual.UUID, invalida)
		require.ErrorIs(t, err, veiculo.ErrPlacaInvalida)
	})
	t.Run("ano inválido", func(t *testing.T) {
		invalido := req
		invalido.Ano = 1800
		_, err := novoFxVeiculos(t).svc.AtualizarVeiculo(ctx, atual.UUID, invalido)
		require.ErrorIs(t, err, veiculo.ErrAnoInvalido)
	})
	t.Run("veículo não encontrado", func(t *testing.T) {
		f := novoFxVeiculos(t)
		f.veiculos.EXPECT().PorUUID(ctx, atual.UUID).Return(readmodel.Veiculo{}, service.ErrVeiculoNaoEncontrado)
		_, err := f.svc.AtualizarVeiculo(ctx, atual.UUID, req)
		require.ErrorIs(t, err, service.ErrVeiculoNaoEncontrado)
	})
	t.Run("devolve o erro da porta ao gravar", func(t *testing.T) {
		f := novoFxVeiculos(t)
		f.veiculos.EXPECT().PorUUID(ctx, atual.UUID).Return(atual, nil)
		f.veiculos.EXPECT().Atualizar(ctx, atual.UUID, gomock.Any()).Return(readmodel.Veiculo{}, service.ErrPlacaDuplicada)
		_, err := f.svc.AtualizarVeiculo(ctx, atual.UUID, req)
		require.ErrorIs(t, err, service.ErrPlacaDuplicada)
	})
	t.Run("remove", func(t *testing.T) {
		f := novoFxVeiculos(t)
		f.veiculos.EXPECT().Remover(ctx, atual.UUID).Return(nil)
		require.NoError(t, f.svc.RemoverVeiculo(ctx, atual.UUID))

		f.veiculos.EXPECT().Remover(ctx, atual.UUID).Return(service.ErrVeiculoEmUso)
		require.ErrorIs(t, f.svc.RemoverVeiculo(ctx, atual.UUID), service.ErrVeiculoEmUso)
	})
}

// ---------------------------------------------------------------- serviços

func TestServicoService(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	ativo := false
	servicos := mockrepo.NewMockServicoRepositorio(gomock.NewController(t))
	svc := service.NewServicoService(servicos)

	// O nome é gravado sem espaços nas pontas.
	servicos.EXPECT().Criar(ctx, service.NovoServico{Nome: "Troca de óleo", PrecoCentavos: 8000, TempoEstimadoMinutos: 30}).
		Return(readmodel.Servico{Nome: "Troca de óleo"}, nil)
	s, err := svc.CriarServico(ctx, dto.CriarServicoRequest{Nome: " Troca de óleo ", PrecoCentavos: 8000, TempoEstimadoMinutos: 30})
	require.NoError(t, err)
	require.Equal(t, "Troca de óleo", s.Nome)

	servicos.EXPECT().Criar(ctx, gomock.Any()).Return(readmodel.Servico{}, service.ErrServicoDuplicado)
	_, err = svc.CriarServico(ctx, dto.CriarServicoRequest{Nome: "Troca"})
	require.ErrorIs(t, err, service.ErrServicoDuplicado)

	servicos.EXPECT().PorUUID(ctx, id).Return(readmodel.Servico{UUID: id}, nil)
	_, err = svc.BuscarServico(ctx, id)
	require.NoError(t, err)

	servicos.EXPECT().Listar(ctx, service.FiltroServicos{ApenasAtivos: true, Busca: "tr", Pagina: service.Pagina{Limite: 20}}).
		Return([]readmodel.Servico{{}}, nil)
	lista, err := svc.ListarServicos(ctx, dto.ListServicosQuery{ApenasAtivos: true, Busca: "tr"})
	require.NoError(t, err)
	require.Len(t, lista, 1)

	servicos.EXPECT().Atualizar(ctx, id, service.AlteracaoServico{NovoServico: service.NovoServico{Nome: "Troca", PrecoCentavos: 9000}, Ativo: false}).
		Return(readmodel.Servico{UUID: id}, nil)
	_, err = svc.AtualizarServico(ctx, id, dto.AtualizarServicoRequest{Nome: " Troca ", PrecoCentavos: 9000, Ativo: &ativo})
	require.NoError(t, err)

	servicos.EXPECT().Inativar(ctx, id).Return(readmodel.Servico{UUID: id, Ativo: false}, nil)
	inativo, err := svc.InativarServico(ctx, id)
	require.NoError(t, err)
	require.False(t, inativo.Ativo)

	servicos.EXPECT().Inativar(ctx, id).Return(readmodel.Servico{}, service.ErrServicoNaoEncontrado)
	_, err = svc.InativarServico(ctx, id)
	require.ErrorIs(t, err, service.ErrServicoNaoEncontrado)
}
