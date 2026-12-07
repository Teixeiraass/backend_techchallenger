package service

import (
	"context"
	"errors"
	"time"

	"github.com/Teixeiraass/backend_techchallenger/internal/dto"
	"github.com/Teixeiraass/backend_techchallenger/internal/readmodel"
	"github.com/Teixeiraass/backend_techchallenger/token"
	"github.com/Teixeiraass/backend_techchallenger/util"
	"github.com/google/uuid"
)

type UsuarioService interface {
	CriarUsuario(ctx context.Context, req dto.CriarUsuarioRequest) (readmodel.Usuario, error)
	BuscarUsuario(ctx context.Context, usuarioUUID uuid.UUID) (readmodel.Usuario, error)
	ListarUsuarios(ctx context.Context, paginacao dto.PaginacaoQuery) ([]readmodel.Usuario, error)
	AtualizarAtivo(ctx context.Context, usuarioUUID uuid.UUID, ativo bool) (readmodel.Usuario, error)
	Login(ctx context.Context, req dto.LoginRequest, userAgent string, clientIp string) (*dto.LoginResponse, error)
	RenewAccessToken(ctx context.Context, req dto.RenewAccessTokenRequest) (*dto.RenewAccessTokenResponse, error)
	Logout(ctx context.Context, sessionID uuid.UUID, usuarioID int64) error
}

type usuarioService struct {
	usuarios   UsuarioRepositorio
	sessoes    SessaoRepositorio
	tokenMaker token.Maker
	config     util.Config
}

func NewUsuarioService(usuarios UsuarioRepositorio, sessoes SessaoRepositorio, tokenMaker token.Maker, config util.Config) UsuarioService {
	return &usuarioService{
		usuarios:   usuarios,
		sessoes:    sessoes,
		tokenMaker: tokenMaker,
		config:     config,
	}
}

func (s *usuarioService) CriarUsuario(ctx context.Context, req dto.CriarUsuarioRequest) (readmodel.Usuario, error) {
	hashSenha, err := util.HashPassword(req.Senha)
	if err != nil {
		return readmodel.Usuario{}, err
	}
	return s.usuarios.Criar(ctx, NovoUsuario{
		Nome:      req.Nome,
		Email:     req.Email,
		HashSenha: hashSenha,
		Papel:     req.Papel,
	})
}

func (s *usuarioService) BuscarUsuario(ctx context.Context, usuarioUUID uuid.UUID) (readmodel.Usuario, error) {
	return s.usuarios.PorUUID(ctx, usuarioUUID)
}

func (s *usuarioService) ListarUsuarios(ctx context.Context, paginacao dto.PaginacaoQuery) ([]readmodel.Usuario, error) {
	return s.usuarios.Listar(ctx, paginaDe(paginacao))
}

func (s *usuarioService) AtualizarAtivo(ctx context.Context, usuarioUUID uuid.UUID, ativo bool) (readmodel.Usuario, error) {
	return s.usuarios.DefinirAtivo(ctx, usuarioUUID, ativo)
}

func (s *usuarioService) Login(ctx context.Context, req dto.LoginRequest, userAgent string, clientIp string) (*dto.LoginResponse, error) {
	usuario, err := s.autenticar(ctx, req)
	if err != nil {
		return nil, err
	}

	accessToken, accessPayload, err := s.emitirToken(usuario, s.config.AccessTokenDuration)
	if err != nil {
		return nil, err
	}
	refreshToken, refreshPayload, err := s.emitirToken(usuario, s.config.RefreshTokenDuration)
	if err != nil {
		return nil, err
	}

	sessao := Sessao{
		ID:           refreshPayload.ID,
		UsuarioID:    usuario.ID,
		RefreshToken: refreshToken,
		UserAgent:    userAgent,
		IPCliente:    clientIp,
		ExpiraEm:     refreshPayload.ExpiredAt,
	}
	if err := s.sessoes.Criar(ctx, sessao); err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		SessionID:             sessao.ID,
		AccessToken:           accessToken,
		AccessTokenExpiresAt:  accessPayload.ExpiredAt,
		RefreshToken:          refreshToken,
		RefreshTokenExpiresAt: refreshPayload.ExpiredAt,
		Usuario:               dto.NewUsuarioResponse(usuario),
	}, nil
}

// autenticar confere e-mail e senha. E-mail inexistente e senha errada dão o
// mesmo erro, para não revelar quais e-mails estão cadastrados.
func (s *usuarioService) autenticar(ctx context.Context, req dto.LoginRequest) (readmodel.Usuario, error) {
	credenciais, err := s.usuarios.CredenciaisPorEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, ErrUsuarioNaoEncontrado) {
			return readmodel.Usuario{}, ErrCredenciaisInvalidas
		}
		return readmodel.Usuario{}, err
	}
	if err := util.CheckPassword(req.Senha, credenciais.HashSenha); err != nil {
		return readmodel.Usuario{}, ErrCredenciaisInvalidas
	}
	if !credenciais.Usuario.Ativo {
		return readmodel.Usuario{}, ErrUsuarioInativo
	}
	return credenciais.Usuario, nil
}

func (s *usuarioService) emitirToken(usuario readmodel.Usuario, validade time.Duration) (string, *token.Payload, error) {
	return s.tokenMaker.CreateToken(usuario.Email, usuario.ID, usuario.UUID, usuario.Papel, validade)
}

func (s *usuarioService) RenewAccessToken(ctx context.Context, req dto.RenewAccessTokenRequest) (*dto.RenewAccessTokenResponse, error) {
	refreshPayload, err := s.tokenMaker.VerifyToken(req.RefreshToken)
	if err != nil {
		return nil, ErrSessaoInvalida
	}

	sessao, err := s.sessoes.PorID(ctx, refreshPayload.ID)
	if err != nil {
		return nil, err
	}
	if !sessao.Vale(refreshPayload.UserID, req.RefreshToken, time.Now()) {
		return nil, ErrSessaoInvalida
	}

	accessToken, accessPayload, err := s.tokenMaker.CreateToken(
		refreshPayload.Username,
		refreshPayload.UserID,
		refreshPayload.UserUUID,
		refreshPayload.Role,
		s.config.AccessTokenDuration,
	)
	if err != nil {
		return nil, err
	}

	return &dto.RenewAccessTokenResponse{
		AccessToken:          accessToken,
		AccessTokenExpiresAt: accessPayload.ExpiredAt,
	}, nil
}

// Logout bloqueia a sessão. Só o dono pode encerrá-la.
func (s *usuarioService) Logout(ctx context.Context, sessionID uuid.UUID, usuarioID int64) error {
	sessao, err := s.sessoes.PorID(ctx, sessionID)
	if err != nil {
		return err
	}
	if sessao.UsuarioID != usuarioID {
		return ErrSessaoInvalida
	}
	return s.sessoes.Bloquear(ctx, sessionID)
}
