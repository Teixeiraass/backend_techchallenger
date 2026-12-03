package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Teixeiraass/backend_techchallenger/internal/dto"
	"github.com/Teixeiraass/backend_techchallenger/internal/readmodel"
	mockrepo "github.com/Teixeiraass/backend_techchallenger/internal/repository/mock"
	"github.com/Teixeiraass/backend_techchallenger/internal/service"
	"github.com/Teixeiraass/backend_techchallenger/token"
	"github.com/Teixeiraass/backend_techchallenger/util"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// fxIdentidade junta os mocks das portas de usuário e sessão ao caso de uso.
type fxIdentidade struct {
	usuarios *mockrepo.MockUsuarioRepositorio
	sessoes  *mockrepo.MockSessaoRepositorio
	maker    token.Maker
	svc      service.UsuarioService
}

func novaFxIdentidade(t *testing.T, maker token.Maker) fxIdentidade {
	ctrl := gomock.NewController(t)
	config := util.Config{
		TokenSymmetricKey:    util.RandomString(32),
		AccessTokenDuration:  time.Minute,
		RefreshTokenDuration: time.Hour,
	}
	if maker == nil {
		var err error
		maker, err = token.NewPasetoMaker(config.TokenSymmetricKey)
		require.NoError(t, err)
	}
	f := fxIdentidade{
		usuarios: mockrepo.NewMockUsuarioRepositorio(ctrl),
		sessoes:  mockrepo.NewMockSessaoRepositorio(ctrl),
		maker:    maker,
	}
	f.svc = service.NewUsuarioService(f.usuarios, f.sessoes, maker, config)
	return f
}

func fxCredenciais(t *testing.T, senha string, ativo bool) service.Credenciais {
	hash, err := util.HashPassword(senha)
	require.NoError(t, err)
	return service.Credenciais{
		Usuario: readmodel.Usuario{
			ID:    util.RandomInt(1, 1000),
			UUID:  util.RandomUuid(),
			Nome:  util.RandomName(),
			Email: util.RandomEmail(),
			Papel: "ATENDENTE",
			Ativo: ativo,
		},
		HashSenha: hash,
	}
}

func TestCriarUsuario(t *testing.T) {
	ctx := context.Background()
	f := novaFxIdentidade(t, nil)
	req := dto.CriarUsuarioRequest{Nome: "Ana", Email: "ana@x.com", Senha: "secret1", Papel: "MECANICO"}

	// A senha nunca chega ao repositório em claro: só o hash.
	f.usuarios.EXPECT().Criar(ctx, gomock.Any()).
		DoAndReturn(func(_ context.Context, novo service.NovoUsuario) (readmodel.Usuario, error) {
			require.Equal(t, "Ana", novo.Nome)
			require.Equal(t, req.Email, novo.Email)
			require.NotEqual(t, req.Senha, novo.HashSenha)
			require.NoError(t, util.CheckPassword(req.Senha, novo.HashSenha))
			return readmodel.Usuario{Email: novo.Email, Papel: novo.Papel}, nil
		})
	u, err := f.svc.CriarUsuario(ctx, req)
	require.NoError(t, err)
	require.Equal(t, "MECANICO", u.Papel)

	f.usuarios.EXPECT().Criar(ctx, gomock.Any()).Return(readmodel.Usuario{}, service.ErrEmailDuplicado)
	_, err = f.svc.CriarUsuario(ctx, req)
	require.ErrorIs(t, err, service.ErrEmailDuplicado)

	// O bcrypt recusa senhas com mais de 72 bytes; nada é gravado.
	_, err = f.svc.CriarUsuario(ctx, dto.CriarUsuarioRequest{Senha: string(make([]byte, 80))})
	require.Error(t, err)
}

func TestBuscarListarAtualizarUsuario(t *testing.T) {
	ctx := context.Background()
	f := novaFxIdentidade(t, nil)
	id := uuid.New()

	f.usuarios.EXPECT().PorUUID(ctx, id).Return(readmodel.Usuario{UUID: id}, nil)
	u, err := f.svc.BuscarUsuario(ctx, id)
	require.NoError(t, err)
	require.Equal(t, id, u.UUID)

	f.usuarios.EXPECT().PorUUID(ctx, id).Return(readmodel.Usuario{}, service.ErrUsuarioNaoEncontrado)
	_, err = f.svc.BuscarUsuario(ctx, id)
	require.ErrorIs(t, err, service.ErrUsuarioNaoEncontrado)

	f.usuarios.EXPECT().Listar(ctx, service.Pagina{Limite: 10, Deslocamento: 10}).Return([]readmodel.Usuario{{}, {}}, nil)
	lista, err := f.svc.ListarUsuarios(ctx, dto.PaginacaoQuery{Pagina: 2, Tamanho: 10})
	require.NoError(t, err)
	require.Len(t, lista, 2)

	f.usuarios.EXPECT().DefinirAtivo(ctx, id, false).Return(readmodel.Usuario{UUID: id}, nil)
	_, err = f.svc.AtualizarAtivo(ctx, id, false)
	require.NoError(t, err)

	f.usuarios.EXPECT().DefinirAtivo(ctx, id, true).Return(readmodel.Usuario{}, service.ErrUsuarioNaoEncontrado)
	_, err = f.svc.AtualizarAtivo(ctx, id, true)
	require.ErrorIs(t, err, service.ErrUsuarioNaoEncontrado)
}

func TestLogin(t *testing.T) {
	ctx := context.Background()
	credenciais := fxCredenciais(t, "secret1", true)
	usuario := credenciais.Usuario
	req := dto.LoginRequest{Email: usuario.Email, Senha: "secret1"}

	t.Run("emite os tokens e abre a sessão", func(t *testing.T) {
		f := novaFxIdentidade(t, nil)
		f.usuarios.EXPECT().CredenciaisPorEmail(ctx, usuario.Email).Return(credenciais, nil)
		f.sessoes.EXPECT().Criar(ctx, gomock.Any()).
			DoAndReturn(func(_ context.Context, sessao service.Sessao) error {
				require.Equal(t, usuario.ID, sessao.UsuarioID)
				require.Equal(t, "agent", sessao.UserAgent)
				require.Equal(t, "127.0.0.1", sessao.IPCliente)
				require.False(t, sessao.Bloqueada)
				require.NotEmpty(t, sessao.RefreshToken)
				return nil
			})

		rsp, err := f.svc.Login(ctx, req, "agent", "127.0.0.1")
		require.NoError(t, err)
		require.NotEmpty(t, rsp.AccessToken)
		require.NotEmpty(t, rsp.RefreshToken)
		require.Equal(t, usuario.Email, rsp.Usuario.Email)

		payload, err := f.maker.VerifyToken(rsp.AccessToken)
		require.NoError(t, err)
		require.Equal(t, "ATENDENTE", payload.Role)
		require.Equal(t, usuario.UUID, payload.UserUUID)

		// A sessão tem o id do refresh token: é por ele que a renovação a acha.
		refresh, err := f.maker.VerifyToken(rsp.RefreshToken)
		require.NoError(t, err)
		require.Equal(t, refresh.ID, rsp.SessionID)
	})
	t.Run("e-mail inexistente responde como senha errada", func(t *testing.T) {
		f := novaFxIdentidade(t, nil)
		f.usuarios.EXPECT().CredenciaisPorEmail(ctx, gomock.Any()).Return(service.Credenciais{}, service.ErrUsuarioNaoEncontrado)
		_, err := f.svc.Login(ctx, req, "", "")
		require.ErrorIs(t, err, service.ErrCredenciaisInvalidas)
	})
	t.Run("falha da porta não vira credencial inválida", func(t *testing.T) {
		f := novaFxIdentidade(t, nil)
		f.usuarios.EXPECT().CredenciaisPorEmail(ctx, gomock.Any()).Return(service.Credenciais{}, errPorta)
		_, err := f.svc.Login(ctx, req, "", "")
		require.ErrorIs(t, err, errPorta)
	})
	t.Run("senha errada", func(t *testing.T) {
		f := novaFxIdentidade(t, nil)
		f.usuarios.EXPECT().CredenciaisPorEmail(ctx, gomock.Any()).Return(credenciais, nil)
		_, err := f.svc.Login(ctx, dto.LoginRequest{Email: usuario.Email, Senha: "wrong12"}, "", "")
		require.ErrorIs(t, err, service.ErrCredenciaisInvalidas)
	})
	t.Run("usuário inativo", func(t *testing.T) {
		f := novaFxIdentidade(t, nil)
		f.usuarios.EXPECT().CredenciaisPorEmail(ctx, gomock.Any()).Return(fxCredenciais(t, "secret1", false), nil)
		_, err := f.svc.Login(ctx, req, "", "")
		require.ErrorIs(t, err, service.ErrUsuarioInativo)
	})
	t.Run("falha ao abrir a sessão", func(t *testing.T) {
		f := novaFxIdentidade(t, nil)
		f.usuarios.EXPECT().CredenciaisPorEmail(ctx, gomock.Any()).Return(credenciais, nil)
		f.sessoes.EXPECT().Criar(ctx, gomock.Any()).Return(errPorta)
		_, err := f.svc.Login(ctx, req, "", "")
		require.ErrorIs(t, err, errPorta)
	})
	t.Run("falha ao emitir o token de acesso", func(t *testing.T) {
		f := novaFxIdentidade(t, makerQueFalha{})
		f.usuarios.EXPECT().CredenciaisPorEmail(ctx, gomock.Any()).Return(credenciais, nil)
		_, err := f.svc.Login(ctx, req, "", "")
		require.ErrorIs(t, err, errToken)
	})
	t.Run("falha ao emitir o refresh token", func(t *testing.T) {
		f := novaFxIdentidade(t, makerQueFalhaDepois(t, 1))
		f.usuarios.EXPECT().CredenciaisPorEmail(ctx, gomock.Any()).Return(credenciais, nil)
		_, err := f.svc.Login(ctx, req, "", "")
		require.ErrorIs(t, err, errToken)
	})
}

var errToken = errors.New("falha ao emitir token")

type makerQueFalha struct{}

func (makerQueFalha) CreateToken(string, int64, uuid.UUID, string, time.Duration) (string, *token.Payload, error) {
	return "", nil, errToken
}

func (makerQueFalha) VerifyToken(string) (*token.Payload, error) {
	return nil, token.ErrInvalidToken
}

// makerLimitado emite tokens de verdade até esgotar as emissões permitidas.
type makerLimitado struct {
	token.Maker
	restantes *int
}

func makerQueFalhaDepois(t *testing.T, emissoes int) makerLimitado {
	maker, err := token.NewPasetoMaker(util.RandomString(32))
	require.NoError(t, err)
	return makerLimitado{Maker: maker, restantes: &emissoes}
}

func (m makerLimitado) CreateToken(u string, id int64, uid uuid.UUID, papel string, d time.Duration) (string, *token.Payload, error) {
	if *m.restantes == 0 {
		return "", nil, errToken
	}
	*m.restantes--
	return m.Maker.CreateToken(u, id, uid, papel, d)
}

func TestRenewAccessToken(t *testing.T) {
	ctx := context.Background()
	usuarioID := int64(7)

	t.Run("sessão válida renova o token de acesso", func(t *testing.T) {
		f := novaFxIdentidade(t, nil)
		refresh, payload, err := f.maker.CreateToken("a@b.com", usuarioID, uuid.New(), "MECANICO", time.Hour)
		require.NoError(t, err)
		f.sessoes.EXPECT().PorID(ctx, payload.ID).
			Return(service.Sessao{ID: payload.ID, UsuarioID: usuarioID, RefreshToken: refresh, ExpiraEm: time.Now().Add(time.Hour)}, nil)

		rsp, err := f.svc.RenewAccessToken(ctx, dto.RenewAccessTokenRequest{RefreshToken: refresh})
		require.NoError(t, err)
		novo, err := f.maker.VerifyToken(rsp.AccessToken)
		require.NoError(t, err)
		require.Equal(t, "MECANICO", novo.Role)
		require.Equal(t, usuarioID, novo.UserID)
	})
	t.Run("token ilegível", func(t *testing.T) {
		f := novaFxIdentidade(t, nil)
		_, err := f.svc.RenewAccessToken(ctx, dto.RenewAccessTokenRequest{RefreshToken: "invalid"})
		require.ErrorIs(t, err, service.ErrSessaoInvalida)
	})
	t.Run("sessão recusada", func(t *testing.T) {
		f := novaFxIdentidade(t, nil)
		refresh, payload, err := f.maker.CreateToken("a@b.com", usuarioID, uuid.New(), "MECANICO", time.Hour)
		require.NoError(t, err)

		f.sessoes.EXPECT().PorID(ctx, payload.ID).Return(service.Sessao{}, service.ErrSessaoInvalida)
		_, err = f.svc.RenewAccessToken(ctx, dto.RenewAccessTokenRequest{RefreshToken: refresh})
		require.ErrorIs(t, err, service.ErrSessaoInvalida)

		f.sessoes.EXPECT().PorID(ctx, payload.ID).Return(service.Sessao{}, errPorta)
		_, err = f.svc.RenewAccessToken(ctx, dto.RenewAccessTokenRequest{RefreshToken: refresh})
		require.ErrorIs(t, err, errPorta)

		// Sessão bloqueada (logout) não renova.
		f.sessoes.EXPECT().PorID(ctx, payload.ID).
			Return(service.Sessao{UsuarioID: usuarioID, RefreshToken: refresh, ExpiraEm: time.Now().Add(time.Hour), Bloqueada: true}, nil)
		_, err = f.svc.RenewAccessToken(ctx, dto.RenewAccessTokenRequest{RefreshToken: refresh})
		require.ErrorIs(t, err, service.ErrSessaoInvalida)
	})
	t.Run("falha ao emitir o novo token", func(t *testing.T) {
		maker := makerQueFalhaDepois(t, 1)
		f := novaFxIdentidade(t, maker)
		refresh, payload, err := maker.CreateToken("a@b.com", usuarioID, uuid.New(), "MECANICO", time.Hour)
		require.NoError(t, err)
		f.sessoes.EXPECT().PorID(ctx, payload.ID).
			Return(service.Sessao{UsuarioID: usuarioID, RefreshToken: refresh, ExpiraEm: time.Now().Add(time.Hour)}, nil)
		_, err = f.svc.RenewAccessToken(ctx, dto.RenewAccessTokenRequest{RefreshToken: refresh})
		require.ErrorIs(t, err, errToken)
	})
}

func TestSessaoVale(t *testing.T) {
	agora := time.Now()
	valida := service.Sessao{UsuarioID: 7, RefreshToken: "token", ExpiraEm: agora.Add(time.Hour)}
	require.True(t, valida.Vale(7, "token", agora))

	bloqueada := valida
	bloqueada.Bloqueada = true
	require.False(t, bloqueada.Vale(7, "token", agora), "sessão encerrada no logout")

	require.False(t, valida.Vale(99, "token", agora), "sessão de outro usuário")
	require.False(t, valida.Vale(7, "outro", agora), "refresh token diferente do guardado")
	require.False(t, valida.Vale(7, "token", agora.Add(2*time.Hour)), "sessão expirada")
	require.True(t, valida.Vale(7, "token", valida.ExpiraEm), "vale até o instante da expiração")
}

func TestLogout(t *testing.T) {
	ctx := context.Background()
	sessaoID := uuid.New()

	t.Run("o dono encerra a sessão", func(t *testing.T) {
		f := novaFxIdentidade(t, nil)
		f.sessoes.EXPECT().PorID(ctx, sessaoID).Return(service.Sessao{ID: sessaoID, UsuarioID: 3}, nil)
		f.sessoes.EXPECT().Bloquear(ctx, sessaoID).Return(nil)
		require.NoError(t, f.svc.Logout(ctx, sessaoID, 3))
	})
	t.Run("sessão inexistente", func(t *testing.T) {
		f := novaFxIdentidade(t, nil)
		f.sessoes.EXPECT().PorID(ctx, sessaoID).Return(service.Sessao{}, service.ErrSessaoInvalida)
		require.ErrorIs(t, f.svc.Logout(ctx, sessaoID, 3), service.ErrSessaoInvalida)
	})
	t.Run("sessão de outro usuário não é bloqueada", func(t *testing.T) {
		f := novaFxIdentidade(t, nil)
		f.sessoes.EXPECT().PorID(ctx, sessaoID).Return(service.Sessao{ID: sessaoID, UsuarioID: 4}, nil)
		require.ErrorIs(t, f.svc.Logout(ctx, sessaoID, 3), service.ErrSessaoInvalida)
	})
	t.Run("falha ao bloquear", func(t *testing.T) {
		f := novaFxIdentidade(t, nil)
		f.sessoes.EXPECT().PorID(ctx, sessaoID).Return(service.Sessao{ID: sessaoID, UsuarioID: 3}, nil)
		f.sessoes.EXPECT().Bloquear(ctx, sessaoID).Return(errPorta)
		require.ErrorIs(t, f.svc.Logout(ctx, sessaoID, 3), errPorta)
	})
}
