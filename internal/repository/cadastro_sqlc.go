package repository

import (
	"context"
	"database/sql"

	db "github.com/Teixeiraass/backend_techchallenger/db/sqlc"
	"github.com/Teixeiraass/backend_techchallenger/internal/readmodel"
	"github.com/Teixeiraass/backend_techchallenger/internal/service"
	"github.com/google/uuid"
)

// ClienteRepositorio implementa service.ClienteRepositorio com o sqlc.
type ClienteRepositorio struct {
	q db.Querier
}

func NewClienteRepositorio(q db.Querier) *ClienteRepositorio {
	return &ClienteRepositorio{q: q}
}

func (r *ClienteRepositorio) Criar(ctx context.Context, novo service.NovoCliente) (readmodel.Cliente, error) {
	row, err := r.q.CreateCliente(ctx, db.CreateClienteParams{
		Nome:          novo.Nome,
		Documento:     novo.Documento,
		TipoDocumento: novo.TipoDocumento,
		Email:         novo.Email,
		Telefone:      novo.Telefone,
	})
	if err != nil {
		if violaUnicidade(err) {
			return readmodel.Cliente{}, service.ErrDocumentoDuplicado
		}
		return readmodel.Cliente{}, err
	}
	return readmodel.DeCliente(row), nil
}

func (r *ClienteRepositorio) PorUUID(ctx context.Context, clienteUUID uuid.UUID) (readmodel.Cliente, error) {
	row, err := r.q.GetCliente(ctx, clienteUUID)
	if err != nil {
		return readmodel.Cliente{}, naoEncontrado(err, service.ErrClienteNaoEncontrado)
	}
	return readmodel.DeCliente(row), nil
}

func (r *ClienteRepositorio) PorDocumento(ctx context.Context, documento string) (readmodel.Cliente, error) {
	row, err := r.q.GetClienteByDocumento(ctx, documento)
	if err != nil {
		return readmodel.Cliente{}, naoEncontrado(err, service.ErrClienteNaoEncontrado)
	}
	return readmodel.DeCliente(row), nil
}

func (r *ClienteRepositorio) Listar(ctx context.Context, filtro service.FiltroClientes) ([]readmodel.Cliente, error) {
	rows, err := r.q.ListClientes(ctx, db.ListClientesParams{
		Busca:        filtro.Busca,
		Limite:       filtro.Limite,
		Deslocamento: filtro.Deslocamento,
	})
	if err != nil {
		return nil, err
	}
	clientes := make([]readmodel.Cliente, 0, len(rows))
	for _, row := range rows {
		clientes = append(clientes, readmodel.DeCliente(row))
	}
	return clientes, nil
}

func (r *ClienteRepositorio) Atualizar(ctx context.Context, clienteUUID uuid.UUID, alteracao service.AlteracaoCliente) (readmodel.Cliente, error) {
	row, err := r.q.UpdateCliente(ctx, db.UpdateClienteParams{
		Uuid:     clienteUUID,
		Nome:     alteracao.Nome,
		Email:    alteracao.Email,
		Telefone: alteracao.Telefone,
	})
	if err != nil {
		return readmodel.Cliente{}, naoEncontrado(err, service.ErrClienteNaoEncontrado)
	}
	return readmodel.DeCliente(row), nil
}

func (r *ClienteRepositorio) Remover(ctx context.Context, clienteUUID uuid.UUID) error {
	if _, err := r.q.DeleteCliente(ctx, clienteUUID); err != nil {
		if violaChaveEstrangeira(err) {
			return service.ErrClienteEmUso
		}
		return naoEncontrado(err, service.ErrClienteNaoEncontrado)
	}
	return nil
}

// VeiculoRepositorio implementa service.VeiculoRepositorio com o sqlc.
type VeiculoRepositorio struct {
	q db.Querier
}

func NewVeiculoRepositorio(q db.Querier) *VeiculoRepositorio {
	return &VeiculoRepositorio{q: q}
}

func (r *VeiculoRepositorio) Criar(ctx context.Context, novo service.NovoVeiculo) (readmodel.Veiculo, error) {
	row, err := r.q.CreateVeiculo(ctx, db.CreateVeiculoParams{
		ClienteID: novo.ClienteID,
		Placa:     novo.Placa,
		Marca:     novo.Marca,
		Modelo:    novo.Modelo,
		Ano:       novo.Ano,
	})
	if err != nil {
		if violaUnicidade(err) {
			return readmodel.Veiculo{}, service.ErrPlacaDuplicada
		}
		return readmodel.Veiculo{}, err
	}
	return readmodel.DeVeiculo(row, uuid.Nil), nil
}

func (r *VeiculoRepositorio) PorUUID(ctx context.Context, veiculoUUID uuid.UUID) (readmodel.Veiculo, error) {
	row, err := r.q.GetVeiculo(ctx, veiculoUUID)
	if err != nil {
		return readmodel.Veiculo{}, naoEncontrado(err, service.ErrVeiculoNaoEncontrado)
	}
	return readmodel.DeVeiculo(row.Veiculo, row.ClienteUuid), nil
}

func (r *VeiculoRepositorio) Listar(ctx context.Context, filtro service.FiltroVeiculos) ([]readmodel.Veiculo, error) {
	rows, err := r.q.ListVeiculos(ctx, db.ListVeiculosParams{
		ClienteID:    idOpcional(filtro.ClienteID),
		Limite:       filtro.Limite,
		Deslocamento: filtro.Deslocamento,
	})
	if err != nil {
		return nil, err
	}
	veiculos := make([]readmodel.Veiculo, 0, len(rows))
	for _, row := range rows {
		veiculos = append(veiculos, readmodel.DeVeiculo(row.Veiculo, row.ClienteUuid))
	}
	return veiculos, nil
}

func (r *VeiculoRepositorio) Atualizar(ctx context.Context, veiculoUUID uuid.UUID, alteracao service.AlteracaoVeiculo) (readmodel.Veiculo, error) {
	row, err := r.q.UpdateVeiculo(ctx, db.UpdateVeiculoParams{
		Uuid:   veiculoUUID,
		Placa:  alteracao.Placa,
		Marca:  alteracao.Marca,
		Modelo: alteracao.Modelo,
		Ano:    alteracao.Ano,
	})
	if err != nil {
		if violaUnicidade(err) {
			return readmodel.Veiculo{}, service.ErrPlacaDuplicada
		}
		return readmodel.Veiculo{}, naoEncontrado(err, service.ErrVeiculoNaoEncontrado)
	}
	return readmodel.DeVeiculo(row, uuid.Nil), nil
}

func (r *VeiculoRepositorio) Remover(ctx context.Context, veiculoUUID uuid.UUID) error {
	if _, err := r.q.DeleteVeiculo(ctx, veiculoUUID); err != nil {
		if violaChaveEstrangeira(err) {
			return service.ErrVeiculoEmUso
		}
		return naoEncontrado(err, service.ErrVeiculoNaoEncontrado)
	}
	return nil
}

// idOpcional converte um id opcional da aplicação para o tipo anulável do banco.
func idOpcional(id *int64) sql.NullInt64 {
	if id == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *id, Valid: true}
}
