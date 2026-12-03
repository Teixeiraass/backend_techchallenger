package service

import (
	"context"
	"time"

	"github.com/Teixeiraass/backend_techchallenger/internal/domain/ordemservico"
	"github.com/Teixeiraass/backend_techchallenger/internal/dto"
	"github.com/google/uuid"
)

// Consultas da OS: detalhe e acompanhamento público pelo repositório;
// listagem e tempo médio pela porta ConsultaOrdensServico. Não alteram
// estado e não abrem transação.

func (s *ordemServicoService) BuscarOrdemServico(ctx context.Context, osUUID uuid.UUID) (*dto.OrdemServicoResponse, error) {
	os, err := s.uow.Leitura().OrdemServico().Carregar(ctx, osUUID)
	if err != nil {
		return nil, err
	}
	return s.montarResposta(ctx, os)
}

// ConsultarAndamento é a consulta pública do cliente. O CPF/CNPJ funciona
// como segundo fator junto com o UUID da OS; se não conferir, a resposta é a
// mesma de OS inexistente para não revelar quais OS existem.
func (s *ordemServicoService) ConsultarAndamento(ctx context.Context, osUUID uuid.UUID, documento string) (*dto.OrdemServicoResponse, error) {
	leitura := s.uow.Leitura()
	os, err := leitura.OrdemServico().Carregar(ctx, osUUID)
	if err != nil {
		return nil, err
	}
	if err := validarTitular(ctx, leitura.Catalogo(), os.ClienteID, documento); err != nil {
		return nil, err
	}
	return s.montarResposta(ctx, os)
}

func (s *ordemServicoService) ListarOrdensServico(ctx context.Context, query dto.ListOrdensServicoQuery) ([]dto.OrdemServicoResumoResponse, error) {
	filtro := FiltroOrdensServico{Status: query.Status, Pagina: paginaDe(query.PaginacaoQuery)}
	if query.ClienteUuid != "" {
		dono, err := buscarClientePorTexto(ctx, s.clientes, query.ClienteUuid)
		if err != nil {
			return nil, err
		}
		filtro.ClienteID = &dono.ID
	}

	resumos, err := s.consultas.Listar(ctx, filtro)
	if err != nil {
		return nil, err
	}

	response := make([]dto.OrdemServicoResumoResponse, 0, len(resumos))
	for _, resumo := range resumos {
		response = append(response, dto.NewOrdemServicoResumoResponse(resumo))
	}
	return response, nil
}

// TempoMedioExecucao calcula a média entre o início da execução e a
// finalização das OS finalizadas, no geral e por serviço.
func (s *ordemServicoService) TempoMedioExecucao(ctx context.Context, query dto.TempoMedioQuery) (*dto.TempoMedioExecucaoResponse, error) {
	periodo, err := periodoDe(query)
	if err != nil {
		return nil, err
	}

	geral, err := s.consultas.TempoMedio(ctx, periodo)
	if err != nil {
		return nil, err
	}
	porServico, err := s.consultas.TempoMedioPorServico(ctx, periodo)
	if err != nil {
		return nil, err
	}

	servicos := make([]dto.TempoMedioServicoResponse, 0, len(porServico))
	for _, linha := range porServico {
		servicos = append(servicos, dto.TempoMedioServicoResponse{
			ServicoUuid:          linha.ServicoUUID,
			ServicoNome:          linha.ServicoNome,
			TempoEstimadoMinutos: linha.TempoEstimadoMinutos,
			TotalOrdens:          linha.TotalOrdens,
			MediaSegundos:        linha.MediaSegundos,
			MediaFormatada:       formatarDuracao(linha.MediaSegundos),
		})
	}

	return &dto.TempoMedioExecucaoResponse{
		TotalOrdens:    geral.TotalOrdens,
		MediaSegundos:  geral.MediaSegundos,
		MediaFormatada: formatarDuracao(geral.MediaSegundos),
		MinimoSegundos: geral.MinimoSegundos,
		MaximoSegundos: geral.MaximoSegundos,
		PorServico:     servicos,
	}, nil
}

// periodoDe monta o período do relatório a partir das datas do filtro.
// data_fim é inclusiva para quem consulta: o período vai até o começo do dia
// seguinte.
func periodoDe(query dto.TempoMedioQuery) (Periodo, error) {
	inicio, err := parseData(query.DataInicio)
	if err != nil {
		return Periodo{}, err
	}
	fim, err := parseData(query.DataFim)
	if err != nil {
		return Periodo{}, err
	}
	if fim != nil {
		diaSeguinte := fim.AddDate(0, 0, 1)
		fim = &diaSeguinte
	}
	if inicio != nil && fim != nil && !inicio.Before(*fim) {
		return Periodo{}, ErrIntervaloDatasInvalido
	}
	return Periodo{Inicio: inicio, Fim: fim}, nil
}

// montarResposta junta o agregado com as leituras de cliente, veículo e
// histórico.
func (s *ordemServicoService) montarResposta(ctx context.Context, os *ordemservico.OrdemServico) (*dto.OrdemServicoResponse, error) {
	catalogo := s.uow.Leitura().Catalogo()
	dono, err := catalogo.ClientePorID(ctx, os.ClienteID)
	if err != nil {
		return nil, err
	}
	v, err := catalogo.VeiculoPorID(ctx, os.VeiculoID)
	if err != nil {
		return nil, err
	}
	historico, err := catalogo.HistoricoDaOS(ctx, os.ID)
	if err != nil {
		return nil, err
	}

	response := dto.NewOrdemServicoResponse(os, dono, v, historico)
	return &response, nil
}

// parseData interpreta a data do filtro (AAAA-MM-DD) no fuso horário do
// servidor (time.Local). O docker-compose.yaml e o Dockerfile fixam
// TZ=America/Sao_Paulo; sem TZ o container usaria UTC e um filtro
// data_fim=2026-11-03 terminaria às 21h de Brasília.
func parseData(valor string) (*time.Time, error) {
	if valor == "" {
		return nil, nil
	}
	data, err := time.ParseInLocation("2006-01-02", valor, time.Local)
	if err != nil {
		return nil, ErrDataInvalida
	}
	return &data, nil
}
