package repository_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	db "github.com/Teixeiraass/backend_techchallenger/db/sqlc"
	"github.com/Teixeiraass/backend_techchallenger/internal/repository"
	"github.com/Teixeiraass/backend_techchallenger/internal/service"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestUsuarioRepositorio(t *testing.T) {
	ctx := context.Background()
	store := novoStore(t)
	repo := repository.NewUsuarioRepositorio(store)
	linha := db.Usuario{ID: 5, Uuid: uuid.New(), Nome: "Ana", Email: "ana@x.com", HashedPassword: "hash", Papel: "MECANICO", Ativo: true}
	novo := service.NovoUsuario{Nome: "Ana", Email: "ana@x.com", HashSenha: "hash", Papel: "MECANICO"}

	store.EXPECT().CreateUsuario(ctx, db.CreateUsuarioParams{Nome: "Ana", Email: "ana@x.com", HashedPassword: "hash", Papel: "MECANICO"}).Return(linha, nil)
	u, err := repo.Criar(ctx, novo)
	require.NoError(t, err)
	require.Equal(t, linha.Uuid, u.UUID)
	require.Equal(t, "MECANICO", u.Papel)

	store.EXPECT().CreateUsuario(ctx, gomock.Any()).Return(db.Usuario{}, errUnicidade)
	_, err = repo.Criar(ctx, novo)
	require.ErrorIs(t, err, service.ErrEmailDuplicado)

	store.EXPECT().CreateUsuario(ctx, gomock.Any()).Return(db.Usuario{}, sql.ErrConnDone)
	_, err = repo.Criar(ctx, novo)
	require.ErrorIs(t, err, sql.ErrConnDone)

	store.EXPECT().GetUsuario(ctx, linha.Uuid).Return(linha, nil)
	u, err = repo.PorUUID(ctx, linha.Uuid)
	require.NoError(t, err)
	require.True(t, u.Ativo)

	store.EXPECT().GetUsuario(ctx, linha.Uuid).Return(db.Usuario{}, sql.ErrNoRows)
	_, err = repo.PorUUID(ctx, linha.Uuid)
	require.ErrorIs(t, err, service.ErrUsuarioNaoEncontrado)

	// Só esta leitura devolve o hash da senha.
	store.EXPECT().GetUsuarioByEmail(ctx, "ana@x.com").Return(linha, nil)
	credenciais, err := repo.CredenciaisPorEmail(ctx, "ana@x.com")
	require.NoError(t, err)
	require.Equal(t, "hash", credenciais.HashSenha)
	require.Equal(t, linha.ID, credenciais.Usuario.ID)

	store.EXPECT().GetUsuarioByEmail(ctx, "ana@x.com").Return(db.Usuario{}, sql.ErrNoRows)
	_, err = repo.CredenciaisPorEmail(ctx, "ana@x.com")
	require.ErrorIs(t, err, service.ErrUsuarioNaoEncontrado)

	store.EXPECT().ListUsuarios(ctx, db.ListUsuariosParams{Limit: 10, Offset: 20}).Return([]db.Usuario{linha}, nil)
	lista, err := repo.Listar(ctx, service.Pagina{Limite: 10, Deslocamento: 20})
	require.NoError(t, err)
	require.Len(t, lista, 1)

	store.EXPECT().ListUsuarios(ctx, gomock.Any()).Return(nil, sql.ErrConnDone)
	_, err = repo.Listar(ctx, service.Pagina{})
	require.ErrorIs(t, err, sql.ErrConnDone)

	store.EXPECT().UpdateUsuarioAtivo(ctx, db.UpdateUsuarioAtivoParams{Uuid: linha.Uuid, Ativo: false}).Return(db.Usuario{Uuid: linha.Uuid}, nil)
	u, err = repo.DefinirAtivo(ctx, linha.Uuid, false)
	require.NoError(t, err)
	require.False(t, u.Ativo)

	store.EXPECT().UpdateUsuarioAtivo(ctx, gomock.Any()).Return(db.Usuario{}, sql.ErrNoRows)
	_, err = repo.DefinirAtivo(ctx, linha.Uuid, true)
	require.ErrorIs(t, err, service.ErrUsuarioNaoEncontrado)
}

func TestSessaoRepositorio(t *testing.T) {
	ctx := context.Background()
	store := novoStore(t)
	repo := repository.NewSessaoRepositorio(store)
	expira := time.Now().Add(time.Hour)
	sessao := service.Sessao{ID: uuid.New(), UsuarioID: 3, RefreshToken: "token", UserAgent: "agent", IPCliente: "127.0.0.1", ExpiraEm: expira}
	linha := db.Sessao{ID: sessao.ID, UsuarioID: 3, RefreshToken: "token", UserAgent: "agent", ClientIp: "127.0.0.1", IsBlocked: true, ExpiresAt: expira}

	store.EXPECT().CreateSessao(ctx, db.CreateSessaoParams{
		ID: sessao.ID, UsuarioID: 3, RefreshToken: "token", UserAgent: "agent", ClientIp: "127.0.0.1", ExpiresAt: expira,
	}).Return(linha, nil)
	require.NoError(t, repo.Criar(ctx, sessao))

	store.EXPECT().CreateSessao(ctx, gomock.Any()).Return(db.Sessao{}, sql.ErrConnDone)
	require.ErrorIs(t, repo.Criar(ctx, sessao), sql.ErrConnDone)

	store.EXPECT().GetSessao(ctx, sessao.ID).Return(linha, nil)
	lida, err := repo.PorID(ctx, sessao.ID)
	require.NoError(t, err)
	require.True(t, lida.Bloqueada)
	require.Equal(t, "127.0.0.1", lida.IPCliente)
	require.Equal(t, expira, lida.ExpiraEm)

	// Sessão que não existe é sessão inválida: quem pergunta não distingue.
	store.EXPECT().GetSessao(ctx, sessao.ID).Return(db.Sessao{}, sql.ErrNoRows)
	_, err = repo.PorID(ctx, sessao.ID)
	require.ErrorIs(t, err, service.ErrSessaoInvalida)

	store.EXPECT().GetSessao(ctx, sessao.ID).Return(db.Sessao{}, sql.ErrConnDone)
	_, err = repo.PorID(ctx, sessao.ID)
	require.ErrorIs(t, err, sql.ErrConnDone)

	store.EXPECT().BlockSessao(ctx, sessao.ID).Return(nil)
	require.NoError(t, repo.Bloquear(ctx, sessao.ID))
}
