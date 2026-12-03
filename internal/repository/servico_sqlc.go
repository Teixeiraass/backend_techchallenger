package repository

import (
	"context"

	db "github.com/Teixeiraass/backend_techchallenger/db/sqlc"
	"github.com/Teixeiraass/backend_techchallenger/internal/readmodel"
	"github.com/Teixeiraass/backend_techchallenger/internal/service"
	"github.com/google/uuid"
)

// ServicoRepositorio implementa service.ServicoRepositorio com o sqlc.
type ServicoRepositorio struct {
	q db.Querier
}

func NewServicoRepositorio(q db.Querier) *ServicoRepositorio {
	return &ServicoRepositorio{q: q}
}

func (r *ServicoRepositorio) Criar(ctx context.Context, novo service.NovoServico) (readmodel.Servico, error) {
	row, err := r.q.CreateServico(ctx, db.CreateServicoParams{
		Nome:                 novo.Nome,
		Descricao:            novo.Descricao,
		PrecoCentavos:        novo.PrecoCentavos,
		TempoEstimadoMinutos: novo.TempoEstimadoMinutos,
	})
	if err != nil {
		if violaUnicidade(err) {
			return readmodel.Servico{}, service.ErrServicoDuplicado
		}
		return readmodel.Servico{}, err
	}
	return readmodel.DeServico(row), nil
}

func (r *ServicoRepositorio) PorUUID(ctx context.Context, servicoUUID uuid.UUID) (readmodel.Servico, error) {
	row, err := r.q.GetServico(ctx, servicoUUID)
	if err != nil {
		return readmodel.Servico{}, naoEncontrado(err, service.ErrServicoNaoEncontrado)
	}
	return readmodel.DeServico(row), nil
}

func (r *ServicoRepositorio) Listar(ctx context.Context, filtro service.FiltroServicos) ([]readmodel.Servico, error) {
	rows, err := r.q.ListServicos(ctx, db.ListServicosParams{
		ApenasAtivos: filtro.ApenasAtivos,
		Busca:        filtro.Busca,
		Limite:       filtro.Limite,
		Deslocamento: filtro.Deslocamento,
	})
	if err != nil {
		return nil, err
	}
	servicos := make([]readmodel.Servico, 0, len(rows))
	for _, row := range rows {
		servicos = append(servicos, readmodel.DeServico(row))
	}
	return servicos, nil
}

func (r *ServicoRepositorio) Atualizar(ctx context.Context, servicoUUID uuid.UUID, alteracao service.AlteracaoServico) (readmodel.Servico, error) {
	row, err := r.q.UpdateServico(ctx, db.UpdateServicoParams{
		Uuid:                 servicoUUID,
		Nome:                 alteracao.Nome,
		Descricao:            alteracao.Descricao,
		PrecoCentavos:        alteracao.PrecoCentavos,
		TempoEstimadoMinutos: alteracao.TempoEstimadoMinutos,
		Ativo:                alteracao.Ativo,
	})
	if err != nil {
		if violaUnicidade(err) {
			return readmodel.Servico{}, service.ErrServicoDuplicado
		}
		return readmodel.Servico{}, naoEncontrado(err, service.ErrServicoNaoEncontrado)
	}
	return readmodel.DeServico(row), nil
}

func (r *ServicoRepositorio) Inativar(ctx context.Context, servicoUUID uuid.UUID) (readmodel.Servico, error) {
	row, err := r.q.InativarServico(ctx, servicoUUID)
	if err != nil {
		return readmodel.Servico{}, naoEncontrado(err, service.ErrServicoNaoEncontrado)
	}
	return readmodel.DeServico(row), nil
}
