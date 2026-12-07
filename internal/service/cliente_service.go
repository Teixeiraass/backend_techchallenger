package service

import (
	"context"

	"github.com/Teixeiraass/backend_techchallenger/internal/domain/cliente"
	"github.com/Teixeiraass/backend_techchallenger/internal/dto"
	"github.com/Teixeiraass/backend_techchallenger/internal/readmodel"
	"github.com/google/uuid"
)

// ClienteService são os casos de uso do cadastro de clientes.
type ClienteService interface {
	CriarCliente(ctx context.Context, req dto.CriarClienteRequest) (readmodel.Cliente, error)
	BuscarCliente(ctx context.Context, clienteUUID uuid.UUID) (readmodel.Cliente, error)
	BuscarClientePorDocumento(ctx context.Context, documento string) (readmodel.Cliente, error)
	ListarClientes(ctx context.Context, query dto.ListClientesQuery) ([]readmodel.Cliente, error)
	AtualizarCliente(ctx context.Context, clienteUUID uuid.UUID, req dto.AtualizarClienteRequest) (readmodel.Cliente, error)
	RemoverCliente(ctx context.Context, clienteUUID uuid.UUID) error
}

type clienteService struct {
	clientes ClienteRepositorio
}

func NewClienteService(clientes ClienteRepositorio) ClienteService {
	return &clienteService{clientes: clientes}
}

// CriarCliente valida o CPF/CNPJ pelo domínio e grava o número normalizado.
func (s *clienteService) CriarCliente(ctx context.Context, req dto.CriarClienteRequest) (readmodel.Cliente, error) {
	documento, err := cliente.NovoDocumento(req.Documento)
	if err != nil {
		return readmodel.Cliente{}, err
	}

	return s.clientes.Criar(ctx, NovoCliente{
		Nome:          req.Nome,
		Documento:     documento.Numero(),
		TipoDocumento: string(documento.Tipo()),
		Email:         req.Email,
		Telefone:      req.Telefone,
	})
}

func (s *clienteService) BuscarCliente(ctx context.Context, clienteUUID uuid.UUID) (readmodel.Cliente, error) {
	return s.clientes.PorUUID(ctx, clienteUUID)
}

func (s *clienteService) BuscarClientePorDocumento(ctx context.Context, valor string) (readmodel.Cliente, error) {
	documento, err := cliente.NovoDocumento(valor)
	if err != nil {
		return readmodel.Cliente{}, err
	}
	return s.clientes.PorDocumento(ctx, documento.Numero())
}

func (s *clienteService) ListarClientes(ctx context.Context, query dto.ListClientesQuery) ([]readmodel.Cliente, error) {
	return s.clientes.Listar(ctx, FiltroClientes{Busca: query.Busca, Pagina: paginaDe(query.PaginacaoQuery)})
}

func (s *clienteService) AtualizarCliente(ctx context.Context, clienteUUID uuid.UUID, req dto.AtualizarClienteRequest) (readmodel.Cliente, error) {
	return s.clientes.Atualizar(ctx, clienteUUID, AlteracaoCliente{
		Nome:     req.Nome,
		Email:    req.Email,
		Telefone: req.Telefone,
	})
}

func (s *clienteService) RemoverCliente(ctx context.Context, clienteUUID uuid.UUID) error {
	return s.clientes.Remover(ctx, clienteUUID)
}

// paginaDe traduz a paginação da requisição para o recorte das portas.
func paginaDe(query dto.PaginacaoQuery) Pagina {
	return Pagina{Limite: query.Limite(), Deslocamento: query.Deslocamento()}
}
