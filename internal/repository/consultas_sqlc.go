package repository

import (
	"context"
	"database/sql"
	"time"

	db "github.com/Teixeiraass/backend_techchallenger/db/sqlc"
	"github.com/Teixeiraass/backend_techchallenger/internal/domain/estoque"
	"github.com/Teixeiraass/backend_techchallenger/internal/readmodel"
	"github.com/Teixeiraass/backend_techchallenger/internal/service"
)

// ConsultaEstoque implementa service.ConsultaEstoque sobre o sqlc.
type ConsultaEstoque struct {
	q db.Querier
}

func NewConsultaEstoque(q db.Querier) *ConsultaEstoque {
	return &ConsultaEstoque{q: q}
}

func (c *ConsultaEstoque) Listar(ctx context.Context, filtro service.FiltroPecas) ([]estoque.Peca, error) {
	linhas, err := c.q.ListPecas(ctx, db.ListPecasParams{
		ApenasAtivas: filtro.ApenasAtivas,
		Tipo:         filtro.Tipo,
		Busca:        filtro.Busca,
		Limite:       filtro.Limite,
		Deslocamento: filtro.Deslocamento,
	})
	if err != nil {
		return nil, err
	}
	return paraPecas(linhas), nil
}

func (c *ConsultaEstoque) EstoqueBaixo(ctx context.Context) ([]estoque.Peca, error) {
	linhas, err := c.q.ListPecasEstoqueBaixo(ctx)
	if err != nil {
		return nil, err
	}
	return paraPecas(linhas), nil
}

func paraPecas(linhas []db.Peca) []estoque.Peca {
	pecas := make([]estoque.Peca, 0, len(linhas))
	for _, linha := range linhas {
		pecas = append(pecas, ParaPeca(linha))
	}
	return pecas
}

func (c *ConsultaEstoque) Movimentos(ctx context.Context, pecaID int64, pagina service.Pagina) ([]readmodel.MovimentoEstoque, error) {
	linhas, err := c.q.ListMovimentosEstoqueByPeca(ctx, db.ListMovimentosEstoqueByPecaParams{
		PecaID: pecaID,
		Limit:  pagina.Limite,
		Offset: pagina.Deslocamento,
	})
	if err != nil {
		return nil, err
	}
	movimentos := make([]readmodel.MovimentoEstoque, 0, len(linhas))
	for _, linha := range linhas {
		movimentos = append(movimentos, readmodel.DeMovimentoEstoque(linha))
	}
	return movimentos, nil
}

// ConsultaOrdensServico implementa service.ConsultaOrdensServico sobre o sqlc.
type ConsultaOrdensServico struct {
	q db.Querier
}

func NewConsultaOrdensServico(q db.Querier) *ConsultaOrdensServico {
	return &ConsultaOrdensServico{q: q}
}

func (c *ConsultaOrdensServico) Listar(ctx context.Context, filtro service.FiltroOrdensServico) ([]readmodel.OrdemServicoResumo, error) {
	linhas, err := c.q.ListOrdensServico(ctx, db.ListOrdensServicoParams{
		Status:       filtro.Status,
		ClienteID:    idOpcional(filtro.ClienteID),
		Limite:       filtro.Limite,
		Deslocamento: filtro.Deslocamento,
	})
	if err != nil {
		return nil, err
	}
	resumos := make([]readmodel.OrdemServicoResumo, 0, len(linhas))
	for _, linha := range linhas {
		resumos = append(resumos, readmodel.DeOrdemServicoResumo(linha))
	}
	return resumos, nil
}

func (c *ConsultaOrdensServico) TempoMedio(ctx context.Context, periodo service.Periodo) (readmodel.TempoMedioExecucao, error) {
	linha, err := c.q.GetTempoMedioExecucao(ctx, db.GetTempoMedioExecucaoParams{
		DataInicio: dataOpcional(periodo.Inicio),
		DataFim:    dataOpcional(periodo.Fim),
	})
	if err != nil {
		return readmodel.TempoMedioExecucao{}, err
	}
	return readmodel.TempoMedioExecucao{
		TotalOrdens:    linha.TotalOrdens,
		MediaSegundos:  int64(linha.MediaSegundos),
		MinimoSegundos: int64(linha.MinimoSegundos),
		MaximoSegundos: int64(linha.MaximoSegundos),
	}, nil
}

func (c *ConsultaOrdensServico) TempoMedioPorServico(ctx context.Context, periodo service.Periodo) ([]readmodel.TempoMedioServico, error) {
	linhas, err := c.q.ListTempoMedioExecucaoPorServico(ctx, db.ListTempoMedioExecucaoPorServicoParams{
		DataInicio: dataOpcional(periodo.Inicio),
		DataFim:    dataOpcional(periodo.Fim),
	})
	if err != nil {
		return nil, err
	}
	servicos := make([]readmodel.TempoMedioServico, 0, len(linhas))
	for _, linha := range linhas {
		servicos = append(servicos, readmodel.TempoMedioServico{
			ServicoUUID:          linha.ServicoUuid,
			ServicoNome:          linha.ServicoNome,
			TempoEstimadoMinutos: linha.TempoEstimadoMinutos,
			TotalOrdens:          linha.TotalOrdens,
			MediaSegundos:        int64(linha.MediaSegundos),
		})
	}
	return servicos, nil
}

// dataOpcional leva um limite de período opcional para o parâmetro anulável da consulta.
func dataOpcional(data *time.Time) sql.NullTime {
	if data == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *data, Valid: true}
}
