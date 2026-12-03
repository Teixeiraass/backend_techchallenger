package repository

import (
	"context"

	db "github.com/Teixeiraass/backend_techchallenger/db/sqlc"
	"github.com/Teixeiraass/backend_techchallenger/internal/readmodel"
	"github.com/Teixeiraass/backend_techchallenger/internal/service"
	"github.com/google/uuid"
)

// UsuarioRepositorio implementa service.UsuarioRepositorio sobre o sqlc.
type UsuarioRepositorio struct {
	q db.Querier
}

func NewUsuarioRepositorio(q db.Querier) *UsuarioRepositorio {
	return &UsuarioRepositorio{q: q}
}

func (r *UsuarioRepositorio) Criar(ctx context.Context, novo service.NovoUsuario) (readmodel.Usuario, error) {
	linha, err := r.q.CreateUsuario(ctx, db.CreateUsuarioParams{
		Nome:           novo.Nome,
		Email:          novo.Email,
		HashedPassword: novo.HashSenha,
		Papel:          novo.Papel,
	})
	if err != nil {
		if violaUnicidade(err) {
			return readmodel.Usuario{}, service.ErrEmailDuplicado
		}
		return readmodel.Usuario{}, err
	}
	return readmodel.DeUsuario(linha), nil
}

func (r *UsuarioRepositorio) PorUUID(ctx context.Context, usuarioUUID uuid.UUID) (readmodel.Usuario, error) {
	linha, err := r.q.GetUsuario(ctx, usuarioUUID)
	if err != nil {
		return readmodel.Usuario{}, naoEncontrado(err, service.ErrUsuarioNaoEncontrado)
	}
	return readmodel.DeUsuario(linha), nil
}

func (r *UsuarioRepositorio) CredenciaisPorEmail(ctx context.Context, email string) (service.Credenciais, error) {
	linha, err := r.q.GetUsuarioByEmail(ctx, email)
	if err != nil {
		return service.Credenciais{}, naoEncontrado(err, service.ErrUsuarioNaoEncontrado)
	}
	return service.Credenciais{Usuario: readmodel.DeUsuario(linha), HashSenha: linha.HashedPassword}, nil
}

func (r *UsuarioRepositorio) Listar(ctx context.Context, pagina service.Pagina) ([]readmodel.Usuario, error) {
	linhas, err := r.q.ListUsuarios(ctx, db.ListUsuariosParams{Limit: pagina.Limite, Offset: pagina.Deslocamento})
	if err != nil {
		return nil, err
	}
	usuarios := make([]readmodel.Usuario, 0, len(linhas))
	for _, linha := range linhas {
		usuarios = append(usuarios, readmodel.DeUsuario(linha))
	}
	return usuarios, nil
}

func (r *UsuarioRepositorio) DefinirAtivo(ctx context.Context, usuarioUUID uuid.UUID, ativo bool) (readmodel.Usuario, error) {
	linha, err := r.q.UpdateUsuarioAtivo(ctx, db.UpdateUsuarioAtivoParams{Uuid: usuarioUUID, Ativo: ativo})
	if err != nil {
		return readmodel.Usuario{}, naoEncontrado(err, service.ErrUsuarioNaoEncontrado)
	}
	return readmodel.DeUsuario(linha), nil
}

// SessaoRepositorio implementa service.SessaoRepositorio sobre o sqlc.
type SessaoRepositorio struct {
	q db.Querier
}

func NewSessaoRepositorio(q db.Querier) *SessaoRepositorio {
	return &SessaoRepositorio{q: q}
}

func (r *SessaoRepositorio) Criar(ctx context.Context, sessao service.Sessao) error {
	_, err := r.q.CreateSessao(ctx, db.CreateSessaoParams{
		ID:           sessao.ID,
		UsuarioID:    sessao.UsuarioID,
		RefreshToken: sessao.RefreshToken,
		UserAgent:    sessao.UserAgent,
		ClientIp:     sessao.IPCliente,
		IsBlocked:    sessao.Bloqueada,
		ExpiresAt:    sessao.ExpiraEm,
	})
	return err
}

func (r *SessaoRepositorio) PorID(ctx context.Context, sessaoID uuid.UUID) (service.Sessao, error) {
	linha, err := r.q.GetSessao(ctx, sessaoID)
	if err != nil {
		return service.Sessao{}, naoEncontrado(err, service.ErrSessaoInvalida)
	}
	return service.Sessao{
		ID:           linha.ID,
		UsuarioID:    linha.UsuarioID,
		RefreshToken: linha.RefreshToken,
		UserAgent:    linha.UserAgent,
		IPCliente:    linha.ClientIp,
		Bloqueada:    linha.IsBlocked,
		ExpiraEm:     linha.ExpiresAt,
	}, nil
}

func (r *SessaoRepositorio) Bloquear(ctx context.Context, sessaoID uuid.UUID) error {
	return r.q.BlockSessao(ctx, sessaoID)
}
