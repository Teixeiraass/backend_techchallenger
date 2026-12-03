package repository_test

import (
	"context"
	"database/sql"
	"testing"

	db "github.com/Teixeiraass/backend_techchallenger/db/sqlc"
	"github.com/Teixeiraass/backend_techchallenger/internal/repository"
	"github.com/Teixeiraass/backend_techchallenger/internal/service"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

// Erros do PostgreSQL que os adaptadores traduzem para erros da aplicação.
var (
	errUnicidade        = &pq.Error{Code: "23505"}
	errChaveEstrangeira = &pq.Error{Code: "23503"}
)

func linhaCliente() db.Cliente {
	return db.Cliente{ID: 7, Uuid: uuid.New(), Nome: "Maria", Documento: "52998224725", TipoDocumento: "CPF", Email: "m@x.com", Telefone: "11"}
}

func TestClienteRepositorioCriar(t *testing.T) {
	ctx := context.Background()
	novo := service.NovoCliente{Nome: "Maria", Documento: "52998224725", TipoDocumento: "CPF", Email: "m@x.com", Telefone: "11"}

	t.Run("grava e devolve o cliente", func(t *testing.T) {
		store := novoStore(t)
		linha := linhaCliente()
		store.EXPECT().CreateCliente(ctx, db.CreateClienteParams{
			Nome: "Maria", Documento: "52998224725", TipoDocumento: "CPF", Email: "m@x.com", Telefone: "11",
		}).Return(linha, nil)

		c, err := repository.NewClienteRepositorio(store).Criar(ctx, novo)
		require.NoError(t, err)
		require.Equal(t, linha.ID, c.ID)
		require.Equal(t, linha.Uuid, c.UUID)
		require.Equal(t, "CPF", c.TipoDocumento)
	})
	t.Run("documento repetido vira ErrDocumentoDuplicado", func(t *testing.T) {
		store := novoStore(t)
		store.EXPECT().CreateCliente(ctx, gomock.Any()).Return(db.Cliente{}, errUnicidade)
		_, err := repository.NewClienteRepositorio(store).Criar(ctx, novo)
		require.ErrorIs(t, err, service.ErrDocumentoDuplicado)
	})
	t.Run("outro erro do banco sobe como está", func(t *testing.T) {
		store := novoStore(t)
		store.EXPECT().CreateCliente(ctx, gomock.Any()).Return(db.Cliente{}, sql.ErrConnDone)
		_, err := repository.NewClienteRepositorio(store).Criar(ctx, novo)
		require.ErrorIs(t, err, sql.ErrConnDone)
	})
}

func TestClienteRepositorioLeituras(t *testing.T) {
	ctx := context.Background()
	store := novoStore(t)
	repo := repository.NewClienteRepositorio(store)
	linha := linhaCliente()

	store.EXPECT().GetCliente(ctx, linha.Uuid).Return(linha, nil)
	c, err := repo.PorUUID(ctx, linha.Uuid)
	require.NoError(t, err)
	require.Equal(t, linha.Email, c.Email)

	store.EXPECT().GetCliente(ctx, linha.Uuid).Return(db.Cliente{}, sql.ErrNoRows)
	_, err = repo.PorUUID(ctx, linha.Uuid)
	require.ErrorIs(t, err, service.ErrClienteNaoEncontrado)

	store.EXPECT().GetClienteByDocumento(ctx, linha.Documento).Return(linha, nil)
	c, err = repo.PorDocumento(ctx, linha.Documento)
	require.NoError(t, err)
	require.Equal(t, linha.Documento, c.Documento)

	store.EXPECT().GetClienteByDocumento(ctx, linha.Documento).Return(db.Cliente{}, sql.ErrNoRows)
	_, err = repo.PorDocumento(ctx, linha.Documento)
	require.ErrorIs(t, err, service.ErrClienteNaoEncontrado)

	store.EXPECT().ListClientes(ctx, db.ListClientesParams{Busca: "ma", Limite: 20, Deslocamento: 40}).Return([]db.Cliente{linha}, nil)
	lista, err := repo.Listar(ctx, service.FiltroClientes{Busca: "ma", Pagina: service.Pagina{Limite: 20, Deslocamento: 40}})
	require.NoError(t, err)
	require.Len(t, lista, 1)
	require.Equal(t, linha.Uuid, lista[0].UUID)

	store.EXPECT().ListClientes(ctx, gomock.Any()).Return(nil, sql.ErrConnDone)
	_, err = repo.Listar(ctx, service.FiltroClientes{})
	require.ErrorIs(t, err, sql.ErrConnDone)
}

func TestClienteRepositorioAtualizarERemover(t *testing.T) {
	ctx := context.Background()
	store := novoStore(t)
	repo := repository.NewClienteRepositorio(store)
	linha := linhaCliente()
	alteracao := service.AlteracaoCliente{Nome: "Novo", Email: "n@x.com", Telefone: "1"}

	store.EXPECT().UpdateCliente(ctx, db.UpdateClienteParams{Uuid: linha.Uuid, Nome: "Novo", Email: "n@x.com", Telefone: "1"}).Return(linha, nil)
	_, err := repo.Atualizar(ctx, linha.Uuid, alteracao)
	require.NoError(t, err)

	store.EXPECT().UpdateCliente(ctx, gomock.Any()).Return(db.Cliente{}, sql.ErrNoRows)
	_, err = repo.Atualizar(ctx, linha.Uuid, alteracao)
	require.ErrorIs(t, err, service.ErrClienteNaoEncontrado)

	store.EXPECT().DeleteCliente(ctx, linha.Uuid).Return(linha.ID, nil)
	require.NoError(t, repo.Remover(ctx, linha.Uuid))

	// Cliente com veículo ou OS: a chave estrangeira barra a remoção.
	store.EXPECT().DeleteCliente(ctx, linha.Uuid).Return(int64(0), errChaveEstrangeira)
	require.ErrorIs(t, repo.Remover(ctx, linha.Uuid), service.ErrClienteEmUso)

	store.EXPECT().DeleteCliente(ctx, linha.Uuid).Return(int64(0), sql.ErrNoRows)
	require.ErrorIs(t, repo.Remover(ctx, linha.Uuid), service.ErrClienteNaoEncontrado)
}

func TestVeiculoRepositorioCriarEAtualizar(t *testing.T) {
	ctx := context.Background()
	store := novoStore(t)
	repo := repository.NewVeiculoRepositorio(store)
	linha := db.Veiculo{ID: 3, Uuid: uuid.New(), ClienteID: 7, Placa: "ABC1D23", Marca: "VW", Modelo: "Gol", Ano: 2019}

	store.EXPECT().CreateVeiculo(ctx, db.CreateVeiculoParams{ClienteID: 7, Placa: "ABC1D23", Marca: "VW", Modelo: "Gol", Ano: 2019}).Return(linha, nil)
	v, err := repo.Criar(ctx, service.NovoVeiculo{ClienteID: 7, Placa: "ABC1D23", Marca: "VW", Modelo: "Gol", Ano: 2019})
	require.NoError(t, err)
	require.Equal(t, linha.Uuid, v.UUID)
	require.Equal(t, int64(7), v.ClienteID)
	require.Equal(t, uuid.Nil, v.ClienteUUID, "quem cria já conhece o dono")

	store.EXPECT().CreateVeiculo(ctx, gomock.Any()).Return(db.Veiculo{}, errUnicidade)
	_, err = repo.Criar(ctx, service.NovoVeiculo{})
	require.ErrorIs(t, err, service.ErrPlacaDuplicada)

	store.EXPECT().CreateVeiculo(ctx, gomock.Any()).Return(db.Veiculo{}, sql.ErrConnDone)
	_, err = repo.Criar(ctx, service.NovoVeiculo{})
	require.ErrorIs(t, err, sql.ErrConnDone)

	alteracao := service.AlteracaoVeiculo{Placa: "XYZ1234", Marca: "Fiat", Modelo: "Uno", Ano: 2010}
	store.EXPECT().UpdateVeiculo(ctx, db.UpdateVeiculoParams{Uuid: linha.Uuid, Placa: "XYZ1234", Marca: "Fiat", Modelo: "Uno", Ano: 2010}).
		Return(db.Veiculo{Uuid: linha.Uuid, Placa: "XYZ1234"}, nil)
	v, err = repo.Atualizar(ctx, linha.Uuid, alteracao)
	require.NoError(t, err)
	require.Equal(t, "XYZ1234", v.Placa)

	store.EXPECT().UpdateVeiculo(ctx, gomock.Any()).Return(db.Veiculo{}, errUnicidade)
	_, err = repo.Atualizar(ctx, linha.Uuid, alteracao)
	require.ErrorIs(t, err, service.ErrPlacaDuplicada)

	store.EXPECT().UpdateVeiculo(ctx, gomock.Any()).Return(db.Veiculo{}, sql.ErrNoRows)
	_, err = repo.Atualizar(ctx, linha.Uuid, alteracao)
	require.ErrorIs(t, err, service.ErrVeiculoNaoEncontrado)
}

func TestVeiculoRepositorioLeiturasERemocao(t *testing.T) {
	ctx := context.Background()
	store := novoStore(t)
	repo := repository.NewVeiculoRepositorio(store)
	donoUUID := uuid.New()
	linha := db.Veiculo{ID: 3, Uuid: uuid.New(), ClienteID: 7, Placa: "ABC1D23"}

	store.EXPECT().GetVeiculo(ctx, linha.Uuid).Return(db.GetVeiculoRow{Veiculo: linha, ClienteUuid: donoUUID}, nil)
	v, err := repo.PorUUID(ctx, linha.Uuid)
	require.NoError(t, err)
	require.Equal(t, donoUUID, v.ClienteUUID)

	store.EXPECT().GetVeiculo(ctx, linha.Uuid).Return(db.GetVeiculoRow{}, sql.ErrNoRows)
	_, err = repo.PorUUID(ctx, linha.Uuid)
	require.ErrorIs(t, err, service.ErrVeiculoNaoEncontrado)

	// Sem filtro de cliente o parâmetro vai nulo.
	store.EXPECT().ListVeiculos(ctx, db.ListVeiculosParams{Limite: 20}).
		Return([]db.ListVeiculosRow{{Veiculo: linha, ClienteUuid: donoUUID}}, nil)
	lista, err := repo.Listar(ctx, service.FiltroVeiculos{Pagina: service.Pagina{Limite: 20}})
	require.NoError(t, err)
	require.Len(t, lista, 1)
	require.Equal(t, donoUUID, lista[0].ClienteUUID)

	clienteID := int64(7)
	store.EXPECT().ListVeiculos(ctx, db.ListVeiculosParams{ClienteID: sql.NullInt64{Int64: 7, Valid: true}, Limite: 20}).
		Return([]db.ListVeiculosRow{}, nil)
	lista, err = repo.Listar(ctx, service.FiltroVeiculos{ClienteID: &clienteID, Pagina: service.Pagina{Limite: 20}})
	require.NoError(t, err)
	require.Empty(t, lista)

	store.EXPECT().ListVeiculos(ctx, gomock.Any()).Return(nil, sql.ErrConnDone)
	_, err = repo.Listar(ctx, service.FiltroVeiculos{})
	require.ErrorIs(t, err, sql.ErrConnDone)

	store.EXPECT().DeleteVeiculo(ctx, linha.Uuid).Return(linha.ID, nil)
	require.NoError(t, repo.Remover(ctx, linha.Uuid))

	store.EXPECT().DeleteVeiculo(ctx, linha.Uuid).Return(int64(0), errChaveEstrangeira)
	require.ErrorIs(t, repo.Remover(ctx, linha.Uuid), service.ErrVeiculoEmUso)

	store.EXPECT().DeleteVeiculo(ctx, linha.Uuid).Return(int64(0), sql.ErrNoRows)
	require.ErrorIs(t, repo.Remover(ctx, linha.Uuid), service.ErrVeiculoNaoEncontrado)
}

func TestServicoRepositorio(t *testing.T) {
	ctx := context.Background()
	store := novoStore(t)
	repo := repository.NewServicoRepositorio(store)
	id := uuid.New()
	novo := service.NovoServico{Nome: "Troca de óleo", Descricao: "Motor", PrecoCentavos: 8000, TempoEstimadoMinutos: 30}

	store.EXPECT().CreateServico(ctx, db.CreateServicoParams{Nome: "Troca de óleo", Descricao: "Motor", PrecoCentavos: 8000, TempoEstimadoMinutos: 30}).
		Return(db.Servico{Uuid: id, Nome: "Troca de óleo", PrecoCentavos: 8000, Ativo: true}, nil)
	s, err := repo.Criar(ctx, novo)
	require.NoError(t, err)
	require.Equal(t, id, s.UUID)
	require.True(t, s.Ativo)

	store.EXPECT().CreateServico(ctx, gomock.Any()).Return(db.Servico{}, errUnicidade)
	_, err = repo.Criar(ctx, novo)
	require.ErrorIs(t, err, service.ErrServicoDuplicado)

	store.EXPECT().CreateServico(ctx, gomock.Any()).Return(db.Servico{}, sql.ErrConnDone)
	_, err = repo.Criar(ctx, novo)
	require.ErrorIs(t, err, sql.ErrConnDone)

	store.EXPECT().GetServico(ctx, id).Return(db.Servico{Uuid: id}, nil)
	_, err = repo.PorUUID(ctx, id)
	require.NoError(t, err)

	store.EXPECT().GetServico(ctx, id).Return(db.Servico{}, sql.ErrNoRows)
	_, err = repo.PorUUID(ctx, id)
	require.ErrorIs(t, err, service.ErrServicoNaoEncontrado)

	store.EXPECT().ListServicos(ctx, db.ListServicosParams{ApenasAtivos: true, Busca: "tr", Limite: 20}).Return([]db.Servico{{Uuid: id}}, nil)
	lista, err := repo.Listar(ctx, service.FiltroServicos{ApenasAtivos: true, Busca: "tr", Pagina: service.Pagina{Limite: 20}})
	require.NoError(t, err)
	require.Len(t, lista, 1)

	store.EXPECT().ListServicos(ctx, gomock.Any()).Return(nil, sql.ErrConnDone)
	_, err = repo.Listar(ctx, service.FiltroServicos{})
	require.ErrorIs(t, err, sql.ErrConnDone)

	alteracao := service.AlteracaoServico{NovoServico: service.NovoServico{Nome: "Troca", PrecoCentavos: 9000}, Ativo: false}
	store.EXPECT().UpdateServico(ctx, db.UpdateServicoParams{Uuid: id, Nome: "Troca", PrecoCentavos: 9000, Ativo: false}).Return(db.Servico{Uuid: id}, nil)
	_, err = repo.Atualizar(ctx, id, alteracao)
	require.NoError(t, err)

	store.EXPECT().UpdateServico(ctx, gomock.Any()).Return(db.Servico{}, errUnicidade)
	_, err = repo.Atualizar(ctx, id, alteracao)
	require.ErrorIs(t, err, service.ErrServicoDuplicado)

	store.EXPECT().UpdateServico(ctx, gomock.Any()).Return(db.Servico{}, sql.ErrNoRows)
	_, err = repo.Atualizar(ctx, id, alteracao)
	require.ErrorIs(t, err, service.ErrServicoNaoEncontrado)

	store.EXPECT().InativarServico(ctx, id).Return(db.Servico{Uuid: id, Ativo: false}, nil)
	inativo, err := repo.Inativar(ctx, id)
	require.NoError(t, err)
	require.False(t, inativo.Ativo)

	store.EXPECT().InativarServico(ctx, id).Return(db.Servico{}, sql.ErrNoRows)
	_, err = repo.Inativar(ctx, id)
	require.ErrorIs(t, err, service.ErrServicoNaoEncontrado)
}
