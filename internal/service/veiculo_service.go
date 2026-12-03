package service

import (
	"context"
	"strings"
	"time"

	"github.com/Teixeiraass/backend_techchallenger/internal/domain/veiculo"
	"github.com/Teixeiraass/backend_techchallenger/internal/dto"
	"github.com/Teixeiraass/backend_techchallenger/internal/readmodel"
	"github.com/google/uuid"
)

// VeiculoService são os casos de uso do cadastro de veículos.
type VeiculoService interface {
	CriarVeiculo(ctx context.Context, req dto.CriarVeiculoRequest) (readmodel.Veiculo, error)
	BuscarVeiculo(ctx context.Context, veiculoUUID uuid.UUID) (readmodel.Veiculo, error)
	ListarVeiculos(ctx context.Context, query dto.ListVeiculosQuery) ([]readmodel.Veiculo, error)
	AtualizarVeiculo(ctx context.Context, veiculoUUID uuid.UUID, req dto.AtualizarVeiculoRequest) (readmodel.Veiculo, error)
	RemoverVeiculo(ctx context.Context, veiculoUUID uuid.UUID) error
}

type veiculoService struct {
	veiculos VeiculoRepositorio
	clientes ClienteRepositorio
	now      func() time.Time
}

func NewVeiculoService(veiculos VeiculoRepositorio, clientes ClienteRepositorio) VeiculoService {
	return &veiculoService{veiculos: veiculos, clientes: clientes, now: time.Now}
}

// CriarVeiculo valida placa e ano pelo domínio e liga o veículo ao dono.
func (s *veiculoService) CriarVeiculo(ctx context.Context, req dto.CriarVeiculoRequest) (readmodel.Veiculo, error) {
	placa, err := s.validar(req.Placa, req.Ano)
	if err != nil {
		return readmodel.Veiculo{}, err
	}

	dono, err := s.clientes.PorUUID(ctx, req.ClienteUuid)
	if err != nil {
		return readmodel.Veiculo{}, err
	}

	criado, err := s.veiculos.Criar(ctx, NovoVeiculo{
		ClienteID: dono.ID,
		Placa:     placa.String(),
		Marca:     strings.TrimSpace(req.Marca),
		Modelo:    strings.TrimSpace(req.Modelo),
		Ano:       req.Ano,
	})
	if err != nil {
		return readmodel.Veiculo{}, err
	}
	criado.ClienteUUID = dono.UUID
	return criado, nil
}

func (s *veiculoService) BuscarVeiculo(ctx context.Context, veiculoUUID uuid.UUID) (readmodel.Veiculo, error) {
	return s.veiculos.PorUUID(ctx, veiculoUUID)
}

func (s *veiculoService) ListarVeiculos(ctx context.Context, query dto.ListVeiculosQuery) ([]readmodel.Veiculo, error) {
	filtro := FiltroVeiculos{Pagina: paginaDe(query.PaginacaoQuery)}
	if query.ClienteUuid != "" {
		dono, err := buscarClientePorTexto(ctx, s.clientes, query.ClienteUuid)
		if err != nil {
			return nil, err
		}
		filtro.ClienteID = &dono.ID
	}
	return s.veiculos.Listar(ctx, filtro)
}

func (s *veiculoService) AtualizarVeiculo(ctx context.Context, veiculoUUID uuid.UUID, req dto.AtualizarVeiculoRequest) (readmodel.Veiculo, error) {
	placa, err := s.validar(req.Placa, req.Ano)
	if err != nil {
		return readmodel.Veiculo{}, err
	}

	atual, err := s.veiculos.PorUUID(ctx, veiculoUUID)
	if err != nil {
		return readmodel.Veiculo{}, err
	}

	atualizado, err := s.veiculos.Atualizar(ctx, veiculoUUID, AlteracaoVeiculo{
		Placa:  placa.String(),
		Marca:  strings.TrimSpace(req.Marca),
		Modelo: strings.TrimSpace(req.Modelo),
		Ano:    req.Ano,
	})
	if err != nil {
		return readmodel.Veiculo{}, err
	}
	atualizado.ClienteUUID = atual.ClienteUUID
	return atualizado, nil
}

func (s *veiculoService) RemoverVeiculo(ctx context.Context, veiculoUUID uuid.UUID) error {
	return s.veiculos.Remover(ctx, veiculoUUID)
}

func (s *veiculoService) validar(placa string, ano int32) (veiculo.Placa, error) {
	validada, err := veiculo.NovaPlaca(placa)
	if err != nil {
		return veiculo.Placa{}, err
	}
	if err := veiculo.ValidarAno(ano, s.now()); err != nil {
		return veiculo.Placa{}, err
	}
	return validada, nil
}

// buscarClientePorTexto resolve o filtro cliente_uuid das listagens. Um UUID
// malformado tem a mesma resposta de um cliente que não existe.
func buscarClientePorTexto(ctx context.Context, clientes ClienteRepositorio, valor string) (readmodel.Cliente, error) {
	clienteUUID, err := uuid.Parse(valor)
	if err != nil {
		return readmodel.Cliente{}, ErrClienteNaoEncontrado
	}
	return clientes.PorUUID(ctx, clienteUUID)
}
