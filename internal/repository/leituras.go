package repository

import (
	db "github.com/Teixeiraass/backend_techchallenger/db/sqlc"
	"github.com/Teixeiraass/backend_techchallenger/internal/readmodel"
	"github.com/google/uuid"
)

// Conversões das linhas do sqlc para os read models. Ficam no adaptador para
// que nenhum pacote de dentro (readmodel, dto, service) conheça o banco.

func deCliente(c db.Cliente) readmodel.Cliente {
	return readmodel.Cliente{ID: c.ID, UUID: c.Uuid, Nome: c.Nome, Documento: c.Documento, TipoDocumento: c.TipoDocumento, Email: c.Email, Telefone: c.Telefone, CriadoEm: c.CreatedAt, AtualizadoEm: c.UpdatedAt}
}

func deVeiculo(v db.Veiculo, clienteUUID uuid.UUID) readmodel.Veiculo {
	return readmodel.Veiculo{ID: v.ID, UUID: v.Uuid, ClienteID: v.ClienteID, ClienteUUID: clienteUUID, Placa: v.Placa, Marca: v.Marca, Modelo: v.Modelo, Ano: v.Ano, CriadoEm: v.CreatedAt, AtualizadoEm: v.UpdatedAt}
}

func deServico(s db.Servico) readmodel.Servico {
	return readmodel.Servico{ID: s.ID, UUID: s.Uuid, Nome: s.Nome, Descricao: s.Descricao, PrecoCentavos: s.PrecoCentavos, TempoEstimadoMinutos: s.TempoEstimadoMinutos, Ativo: s.Ativo, CriadoEm: s.CreatedAt, AtualizadoEm: s.UpdatedAt}
}

func deMovimentoEstoque(m db.MovimentoEstoque) readmodel.MovimentoEstoque {
	mov := readmodel.MovimentoEstoque{ID: m.ID, UUID: m.Uuid, PecaID: m.PecaID, Tipo: m.Tipo, Quantidade: m.Quantidade, SaldoAnterior: m.SaldoAnterior, SaldoPosterior: m.SaldoPosterior, Observacao: m.Observacao, CriadoEm: m.CreatedAt}
	if m.OrdemServicoID.Valid {
		id := m.OrdemServicoID.Int64
		mov.OrdemServicoID = &id
	}
	if m.UsuarioID.Valid {
		id := m.UsuarioID.Int64
		mov.UsuarioID = &id
	}
	return mov
}

func deUsuario(u db.Usuario) readmodel.Usuario {
	return readmodel.Usuario{ID: u.ID, UUID: u.Uuid, Nome: u.Nome, Email: u.Email, Papel: u.Papel, Ativo: u.Ativo, CriadoEm: u.CreatedAt}
}

func deHistoricoStatus(h db.HistoricoStatusOS) readmodel.HistoricoStatus {
	return readmodel.HistoricoStatus{StatusAnterior: h.StatusAnterior, StatusNovo: h.StatusNovo, Observacao: h.Observacao, CriadoEm: h.CreatedAt}
}

func deOrdemServicoResumo(row db.ListOrdensServicoRow) readmodel.OrdemServicoResumo {
	return readmodel.OrdemServicoResumo{
		UUID:               row.OrdemServico.Uuid,
		Status:             row.OrdemServico.Status,
		OrcamentoStatus:    row.OrdemServico.OrcamentoStatus,
		ValorTotalCentavos: row.OrdemServico.ValorTotalCentavos,
		ClienteUUID:        row.ClienteUuid,
		ClienteNome:        row.ClienteNome,
		ClienteDocumento:   row.ClienteDocumento,
		VeiculoUUID:        row.VeiculoUuid,
		VeiculoPlaca:       row.VeiculoPlaca,
		CriadaEm:           row.OrdemServico.CreatedAt,
		AtualizadaEm:       row.OrdemServico.UpdatedAt,
	}
}
