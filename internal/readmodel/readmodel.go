// Package readmodel contém as projeções de leitura usadas pelas respostas da
// API: dados planos, sem regra de negócio. O pacote não conhece o banco:
// quem monta estes tipos a partir das linhas do sqlc são os adaptadores de
// internal/repository. Os DTOs dependem destes tipos (e do domínio).
package readmodel

import (
	"time"

	"github.com/google/uuid"
)

type Cliente struct {
	ID            int64
	UUID          uuid.UUID
	Nome          string
	Documento     string
	TipoDocumento string
	Email         string
	Telefone      string
	CriadoEm      time.Time
	AtualizadoEm  time.Time
}

type Veiculo struct {
	ID           int64
	UUID         uuid.UUID
	ClienteID    int64
	ClienteUUID  uuid.UUID
	Placa        string
	Marca        string
	Modelo       string
	Ano          int32
	CriadoEm     time.Time
	AtualizadoEm time.Time
}

type Servico struct {
	ID                   int64
	UUID                 uuid.UUID
	Nome                 string
	Descricao            string
	PrecoCentavos        int64
	TempoEstimadoMinutos int32
	Ativo                bool
	CriadoEm             time.Time
	AtualizadoEm         time.Time
}

type MovimentoEstoque struct {
	ID             int64
	UUID           uuid.UUID
	PecaID         int64
	Tipo           string
	Quantidade     int32
	SaldoAnterior  int32
	SaldoPosterior int32
	OrdemServicoID *int64
	UsuarioID      *int64
	Observacao     string
	CriadoEm       time.Time
}

type Usuario struct {
	ID       int64
	UUID     uuid.UUID
	Nome     string
	Email    string
	Papel    string
	Ativo    bool
	CriadoEm time.Time
}

// HistoricoStatus é uma linha de historico_status_os.
type HistoricoStatus struct {
	StatusAnterior string
	StatusNovo     string
	Observacao     string
	CriadoEm       time.Time
}

// OrdemServicoResumo é a linha da listagem administrativa de OS.
type OrdemServicoResumo struct {
	UUID               uuid.UUID
	Status             string
	OrcamentoStatus    string
	ValorTotalCentavos int64
	ClienteUUID        uuid.UUID
	ClienteNome        string
	ClienteDocumento   string
	VeiculoUUID        uuid.UUID
	VeiculoPlaca       string
	CriadaEm           time.Time
	AtualizadaEm       time.Time
}

// TempoMedioExecucao resume, em segundos, o tempo entre o início da execução
// e a finalização das OS do período.
type TempoMedioExecucao struct {
	TotalOrdens    int64
	MediaSegundos  int64
	MinimoSegundos int64
	MaximoSegundos int64
}

// TempoMedioServico é a linha do mesmo relatório para um serviço do catálogo.
type TempoMedioServico struct {
	ServicoUUID          uuid.UUID
	ServicoNome          string
	TempoEstimadoMinutos int32
	TotalOrdens          int64
	MediaSegundos        int64
}
