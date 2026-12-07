package service_test

import (
	"context"
	"testing"

	"github.com/Teixeiraass/backend_techchallenger/internal/domain/ordemservico"
	"github.com/Teixeiraass/backend_techchallenger/internal/dto"
	"github.com/Teixeiraass/backend_techchallenger/internal/service"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// Decisão do orçamento notificada por um sistema externo (webhook): quem
// chama já foi autenticado pela chave de integração, então não há CPF/CNPJ.

func TestRegistrarDecisaoOrcamentoAprovado(t *testing.T) {
	a := novaApp(t)
	peca := fxPeca(5, 1)
	os := a.os(ordemservico.StatusAguardandoAprovacao, ordemservico.OrcamentoAguardando)
	os.Itens = []ordemservico.Item{fxItemPeca(peca, 2)}
	// Aprovação e início da execução, como na rota do cliente.
	a.osRepo.EXPECT().CarregarParaAtualizar(gomock.Any(), os.UUID).Times(2).Return(os, nil)
	a.leitura(os)
	salvos := a.salva()
	a.baixaOK(peca)

	rsp, err := a.svc.RegistrarDecisaoOrcamento(context.Background(), os.UUID, dto.NotificacaoOrcamentoRequest{
		Decisao: dto.DecisaoOrcamentoAprovado, Origem: " portal-do-cliente ",
	})
	require.NoError(t, err)
	require.Empty(t, rsp.Aviso)
	require.Len(t, *salvos, 2)
	require.Equal(t, ordemservico.OrcamentoAprovado, (*salvos)[0].StatusOrcamento)
	requireHistorico(t, (*salvos)[0], "Orçamento aprovado pelo cliente, notificado por portal-do-cliente")
	require.Equal(t, ordemservico.StatusEmExecucao, (*salvos)[1].Status)
	require.Contains(t, a.eventos.nomes(), ordemservico.NomeOrcamentoAprovado)
	require.Contains(t, a.eventos.nomes(), ordemservico.NomeExecucaoIniciada)
}

func TestRegistrarDecisaoOrcamentoRecusado(t *testing.T) {
	a := novaApp(t)
	os := a.os(ordemservico.StatusAguardandoAprovacao, ordemservico.OrcamentoAguardando)
	a.trava(os)
	a.leitura(os)
	salvos := a.salva()

	// Sem origem informada, o histórico diz só que veio de fora.
	_, err := a.svc.RegistrarDecisaoOrcamento(context.Background(), os.UUID, dto.NotificacaoOrcamentoRequest{Decisao: dto.DecisaoOrcamentoRecusado})
	require.NoError(t, err)
	require.Len(t, *salvos, 1)
	require.Equal(t, ordemservico.StatusEmDiagnostico, (*salvos)[0].Status)
	require.Equal(t, ordemservico.OrcamentoRejeitado, (*salvos)[0].StatusOrcamento)
	requireHistorico(t, (*salvos)[0], "Orçamento rejeitado pelo cliente, notificado por sistema externo")
	require.Equal(t, []string{ordemservico.NomeOrcamentoRejeitado}, a.eventos.nomes())
}

func TestRegistrarDecisaoOrcamentoRespeitaAsRegrasDoOrcamento(t *testing.T) {
	ctx := context.Background()

	t.Run("OS que não aguarda aprovação", func(t *testing.T) {
		a := novaApp(t)
		os := a.os(ordemservico.StatusEmDiagnostico, ordemservico.OrcamentoNaoEnviado)
		a.trava(os)
		_, err := a.svc.RegistrarDecisaoOrcamento(ctx, os.UUID, dto.NotificacaoOrcamentoRequest{Decisao: dto.DecisaoOrcamentoAprovado})
		require.ErrorIs(t, err, ordemservico.ErrOrcamentoNaoAguardando)
		require.Empty(t, a.eventos.eventos)
	})
	t.Run("recusa depois de aprovado", func(t *testing.T) {
		a := novaApp(t)
		os := a.os(ordemservico.StatusEmExecucao, ordemservico.OrcamentoAprovado)
		a.trava(os)
		_, err := a.svc.RegistrarDecisaoOrcamento(ctx, os.UUID, dto.NotificacaoOrcamentoRequest{Decisao: dto.DecisaoOrcamentoRecusado})
		require.ErrorIs(t, err, ordemservico.ErrOrcamentoNaoAguardando)
	})
	t.Run("notificação de aprovação repetida é idempotente", func(t *testing.T) {
		a := novaApp(t)
		os := a.os(ordemservico.StatusEmExecucao, ordemservico.OrcamentoAprovado)
		a.trava(os)
		a.leitura(os)
		salvos := a.salva()
		rsp, err := a.svc.RegistrarDecisaoOrcamento(ctx, os.UUID, dto.NotificacaoOrcamentoRequest{Decisao: dto.DecisaoOrcamentoAprovado})
		require.NoError(t, err)
		require.Equal(t, "Orçamento já aprovado", rsp.Aviso)
		require.Empty(t, *salvos, "nada é gravado de novo")
	})
	t.Run("OS inexistente", func(t *testing.T) {
		a := novaApp(t)
		a.osRepo.EXPECT().CarregarParaAtualizar(gomock.Any(), gomock.Any()).Return(nil, service.ErrOSNaoEncontrada)
		_, err := a.svc.RegistrarDecisaoOrcamento(ctx, uuid.New(), dto.NotificacaoOrcamentoRequest{Decisao: dto.DecisaoOrcamentoAprovado})
		require.ErrorIs(t, err, service.ErrOSNaoEncontrada)
	})
}
