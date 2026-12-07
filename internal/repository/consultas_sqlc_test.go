package repository_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	db "github.com/Teixeiraass/backend_techchallenger/db/sqlc"
	"github.com/Teixeiraass/backend_techchallenger/internal/repository"
	"github.com/Teixeiraass/backend_techchallenger/internal/service"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestConsultaEstoque(t *testing.T) {
	ctx := context.Background()
	store := novoStore(t)
	consulta := repository.NewConsultaEstoque(store)
	linha := db.Peca{ID: 1, Uuid: uuid.New(), Codigo: "A", Tipo: "PECA", QuantidadeEstoque: 1, EstoqueMinimo: 2, Ativo: true}

	store.EXPECT().ListPecas(ctx, db.ListPecasParams{ApenasAtivas: true, Tipo: "PECA", Busca: "a", Limite: 20, Deslocamento: 40}).Return([]db.Peca{linha}, nil)
	pecas, err := consulta.Listar(ctx, service.FiltroPecas{ApenasAtivas: true, Tipo: "PECA", Busca: "a", Pagina: service.Pagina{Limite: 20, Deslocamento: 40}})
	require.NoError(t, err)
	require.Len(t, pecas, 1)
	require.Equal(t, linha.Uuid, pecas[0].UUID)
	require.Equal(t, int32(1), pecas[0].Saldo)
	require.True(t, pecas[0].EstoqueBaixo())

	store.EXPECT().ListPecas(ctx, gomock.Any()).Return(nil, sql.ErrConnDone)
	_, err = consulta.Listar(ctx, service.FiltroPecas{})
	require.ErrorIs(t, err, sql.ErrConnDone)

	store.EXPECT().ListPecasEstoqueBaixo(ctx).Return([]db.Peca{{Codigo: "B"}}, nil)
	pecas, err = consulta.EstoqueBaixo(ctx)
	require.NoError(t, err)
	require.Equal(t, "B", pecas[0].Codigo)

	store.EXPECT().ListPecasEstoqueBaixo(ctx).Return(nil, sql.ErrConnDone)
	_, err = consulta.EstoqueBaixo(ctx)
	require.ErrorIs(t, err, sql.ErrConnDone)

	// O movimento de uma baixa aponta a OS; o de uma reposição manual, não.
	store.EXPECT().ListMovimentosEstoqueByPeca(ctx, db.ListMovimentosEstoqueByPecaParams{PecaID: 1, Limit: 20, Offset: 20}).
		Return([]db.MovimentoEstoque{
			{PecaID: 1, Tipo: "SAIDA", Quantidade: 2, OrdemServicoID: sql.NullInt64{Int64: 9, Valid: true}},
			{PecaID: 1, Tipo: "ENTRADA", Quantidade: 5, UsuarioID: sql.NullInt64{Int64: 3, Valid: true}},
		}, nil)
	movimentos, err := consulta.Movimentos(ctx, 1, service.Pagina{Limite: 20, Deslocamento: 20})
	require.NoError(t, err)
	require.Len(t, movimentos, 2)
	require.Equal(t, int64(9), *movimentos[0].OrdemServicoID)
	require.Nil(t, movimentos[0].UsuarioID)
	require.Nil(t, movimentos[1].OrdemServicoID)
	require.Equal(t, int64(3), *movimentos[1].UsuarioID)

	store.EXPECT().ListMovimentosEstoqueByPeca(ctx, gomock.Any()).Return(nil, sql.ErrConnDone)
	_, err = consulta.Movimentos(ctx, 1, service.Pagina{})
	require.ErrorIs(t, err, sql.ErrConnDone)
}

func TestConsultaOrdensServicoListar(t *testing.T) {
	ctx := context.Background()
	store := novoStore(t)
	consulta := repository.NewConsultaOrdensServico(store)
	linha := db.ListOrdensServicoRow{
		OrdemServico: db.OrdemServico{ID: 1, Uuid: uuid.New(), Status: "RECEBIDA", OrcamentoStatus: "NAO_ENVIADO", ValorTotalCentavos: 12500},
		ClienteUuid:  uuid.New(), ClienteNome: "Maria", ClienteDocumento: "52998224725",
		VeiculoUuid: uuid.New(), VeiculoPlaca: "ABC1D23",
	}

	// Sem cliente no filtro o parâmetro vai nulo.
	store.EXPECT().ListOrdensServico(ctx, db.ListOrdensServicoParams{Status: "RECEBIDA", Limite: 10, Deslocamento: 10}).
		Return([]db.ListOrdensServicoRow{linha}, nil)
	resumos, err := consulta.Listar(ctx, service.FiltroOrdensServico{Status: "RECEBIDA", Pagina: service.Pagina{Limite: 10, Deslocamento: 10}})
	require.NoError(t, err)
	require.Len(t, resumos, 1)
	require.Equal(t, linha.OrdemServico.Uuid, resumos[0].UUID)
	require.Equal(t, int64(12500), resumos[0].ValorTotalCentavos)
	require.Equal(t, "Maria", resumos[0].ClienteNome)
	require.Equal(t, "ABC1D23", resumos[0].VeiculoPlaca)

	clienteID := int64(7)
	store.EXPECT().ListOrdensServico(ctx, db.ListOrdensServicoParams{ClienteID: sql.NullInt64{Int64: 7, Valid: true}, Limite: 20}).
		Return([]db.ListOrdensServicoRow{}, nil)
	resumos, err = consulta.Listar(ctx, service.FiltroOrdensServico{ClienteID: &clienteID, Pagina: service.Pagina{Limite: 20}})
	require.NoError(t, err)
	require.Empty(t, resumos)

	store.EXPECT().ListOrdensServico(ctx, gomock.Any()).Return(nil, sql.ErrConnDone)
	_, err = consulta.Listar(ctx, service.FiltroOrdensServico{})
	require.ErrorIs(t, err, sql.ErrConnDone)
}

func TestConsultaOrdensServicoTempoMedio(t *testing.T) {
	ctx := context.Background()
	store := novoStore(t)
	consulta := repository.NewConsultaOrdensServico(store)
	inicio := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	fim := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	periodo := service.Periodo{Inicio: &inicio, Fim: &fim}
	servicoUUID := uuid.New()

	store.EXPECT().GetTempoMedioExecucao(ctx, db.GetTempoMedioExecucaoParams{
		DataInicio: sql.NullTime{Time: inicio, Valid: true},
		DataFim:    sql.NullTime{Time: fim, Valid: true},
	}).Return(db.GetTempoMedioExecucaoRow{TotalOrdens: 2, MediaSegundos: 5400.7, MinimoSegundos: 1800, MaximoSegundos: 9000}, nil)
	geral, err := consulta.TempoMedio(ctx, periodo)
	require.NoError(t, err)
	require.Equal(t, int64(2), geral.TotalOrdens)
	require.Equal(t, int64(5400), geral.MediaSegundos, "a fração de segundo é descartada")
	require.Equal(t, int64(1800), geral.MinimoSegundos)
	require.Equal(t, int64(9000), geral.MaximoSegundos)

	// Período aberto: os dois limites vão nulos.
	store.EXPECT().GetTempoMedioExecucao(ctx, db.GetTempoMedioExecucaoParams{}).Return(db.GetTempoMedioExecucaoRow{}, nil)
	_, err = consulta.TempoMedio(ctx, service.Periodo{})
	require.NoError(t, err)

	store.EXPECT().GetTempoMedioExecucao(ctx, gomock.Any()).Return(db.GetTempoMedioExecucaoRow{}, sql.ErrConnDone)
	_, err = consulta.TempoMedio(ctx, service.Periodo{})
	require.ErrorIs(t, err, sql.ErrConnDone)

	store.EXPECT().ListTempoMedioExecucaoPorServico(ctx, db.ListTempoMedioExecucaoPorServicoParams{
		DataInicio: sql.NullTime{Time: inicio, Valid: true},
		DataFim:    sql.NullTime{Time: fim, Valid: true},
	}).Return([]db.ListTempoMedioExecucaoPorServicoRow{
		{ServicoUuid: servicoUUID, ServicoNome: "Troca de óleo", TempoEstimadoMinutos: 30, TotalOrdens: 1, MediaSegundos: 600},
	}, nil)
	porServico, err := consulta.TempoMedioPorServico(ctx, periodo)
	require.NoError(t, err)
	require.Len(t, porServico, 1)
	require.Equal(t, servicoUUID, porServico[0].ServicoUUID)
	require.Equal(t, int32(30), porServico[0].TempoEstimadoMinutos)
	require.Equal(t, int64(600), porServico[0].MediaSegundos)

	store.EXPECT().ListTempoMedioExecucaoPorServico(ctx, gomock.Any()).Return(nil, sql.ErrConnDone)
	_, err = consulta.TempoMedioPorServico(ctx, service.Periodo{})
	require.ErrorIs(t, err, sql.ErrConnDone)
}
