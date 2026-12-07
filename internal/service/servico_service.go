package service

import (
	"context"
	"strings"

	"github.com/Teixeiraass/backend_techchallenger/internal/dto"
	"github.com/Teixeiraass/backend_techchallenger/internal/readmodel"
	"github.com/google/uuid"
)

// ServicoService gerencia o catálogo de serviços oferecidos pela oficina.
type ServicoService interface {
	CriarServico(ctx context.Context, req dto.CriarServicoRequest) (readmodel.Servico, error)
	BuscarServico(ctx context.Context, servicoUUID uuid.UUID) (readmodel.Servico, error)
	ListarServicos(ctx context.Context, query dto.ListServicosQuery) ([]readmodel.Servico, error)
	AtualizarServico(ctx context.Context, servicoUUID uuid.UUID, req dto.AtualizarServicoRequest) (readmodel.Servico, error)
	InativarServico(ctx context.Context, servicoUUID uuid.UUID) (readmodel.Servico, error)
}

type servicoService struct {
	servicos ServicoRepositorio
}

func NewServicoService(servicos ServicoRepositorio) ServicoService {
	return &servicoService{servicos: servicos}
}

func (s *servicoService) CriarServico(ctx context.Context, req dto.CriarServicoRequest) (readmodel.Servico, error) {
	return s.servicos.Criar(ctx, NovoServico{
		Nome:                 strings.TrimSpace(req.Nome),
		Descricao:            req.Descricao,
		PrecoCentavos:        req.PrecoCentavos,
		TempoEstimadoMinutos: req.TempoEstimadoMinutos,
	})
}

func (s *servicoService) BuscarServico(ctx context.Context, servicoUUID uuid.UUID) (readmodel.Servico, error) {
	return s.servicos.PorUUID(ctx, servicoUUID)
}

func (s *servicoService) ListarServicos(ctx context.Context, query dto.ListServicosQuery) ([]readmodel.Servico, error) {
	return s.servicos.Listar(ctx, FiltroServicos{
		Busca:        query.Busca,
		ApenasAtivos: query.ApenasAtivos,
		Pagina:       paginaDe(query.PaginacaoQuery),
	})
}

func (s *servicoService) AtualizarServico(ctx context.Context, servicoUUID uuid.UUID, req dto.AtualizarServicoRequest) (readmodel.Servico, error) {
	return s.servicos.Atualizar(ctx, servicoUUID, AlteracaoServico{
		NovoServico: NovoServico{
			Nome:                 strings.TrimSpace(req.Nome),
			Descricao:            req.Descricao,
			PrecoCentavos:        req.PrecoCentavos,
			TempoEstimadoMinutos: req.TempoEstimadoMinutos,
		},
		Ativo: *req.Ativo,
	})
}

// InativarServico remove o serviço do catálogo sem apagar o histórico das OS
// que já o usaram: serviço inativo não entra em OS nova.
func (s *servicoService) InativarServico(ctx context.Context, servicoUUID uuid.UUID) (readmodel.Servico, error) {
	return s.servicos.Inativar(ctx, servicoUUID)
}
