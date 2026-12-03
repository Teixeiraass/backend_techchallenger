package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Teixeiraass/backend_techchallenger/internal/readmodel"
	"github.com/Teixeiraass/backend_techchallenger/token"
	"github.com/Teixeiraass/backend_techchallenger/util"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// leitorFalso responde no lugar do caso de uso de usuários e conta as consultas.
type leitorFalso struct {
	usuario  readmodel.Usuario
	err      error
	chamadas int
}

func (l *leitorFalso) BuscarUsuario(context.Context, uuid.UUID) (readmodel.Usuario, error) {
	l.chamadas++
	return l.usuario, l.err
}

var errUsuarioNaoEncontrado = errors.New("usuário não encontrado")

func TestAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tokenMaker, err := token.NewPasetoMaker(util.RandomString(32))
	require.NoError(t, err)

	testCases := []struct {
		name          string
		setupAuth     func(t *testing.T, request *http.Request, tokenMaker token.Maker)
		leitor        leitorFalso
		consultas     int
		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
	}{
		{
			name: "OK",
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker token.Maker) {
				AddAuthorization(t, request, tokenMaker, AuthorizationTypeBearer, "user", util.RandomInt(1, 10), util.RandomUuid(), PapelAtendente, time.Minute)
			},
			leitor:    leitorFalso{usuario: readmodel.Usuario{Ativo: true, Papel: PapelAtendente}, err: nil},
			consultas: 1,
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name:      "NoAuthorization",
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker token.Maker) {},
			consultas: 0,
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusUnauthorized, recorder.Code)
			},
		},
		{
			name: "UnsupportedAuthorization",
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker token.Maker) {
				AddAuthorization(t, request, tokenMaker, "unsupported", "user", util.RandomInt(1, 10), util.RandomUuid(), PapelAtendente, time.Minute)
			},
			consultas: 0,
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusUnauthorized, recorder.Code)
			},
		},
		{
			name: "InvalidAuthorizationFormat",
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker token.Maker) {
				AddAuthorization(t, request, tokenMaker, "", "user", util.RandomInt(1, 10), util.RandomUuid(), PapelAtendente, time.Minute)
			},
			consultas: 0,
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusUnauthorized, recorder.Code)
			},
		},
		{
			name: "ExpiredToken",
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker token.Maker) {
				AddAuthorization(t, request, tokenMaker, AuthorizationTypeBearer, "user", util.RandomInt(1, 10), util.RandomUuid(), PapelAtendente, -time.Minute)
			},
			consultas: 0,
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusUnauthorized, recorder.Code)
			},
		},
		{
			name: "UserNotFound",
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker token.Maker) {
				AddAuthorization(t, request, tokenMaker, AuthorizationTypeBearer, "user", util.RandomInt(1, 10), util.RandomUuid(), PapelAtendente, time.Minute)
			},
			leitor:    leitorFalso{usuario: readmodel.Usuario{}, err: errUsuarioNaoEncontrado},
			consultas: 1,
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusUnauthorized, recorder.Code)
			},
		},
		{
			name: "InactiveUser",
			setupAuth: func(t *testing.T, request *http.Request, tokenMaker token.Maker) {
				AddAuthorization(t, request, tokenMaker, AuthorizationTypeBearer, "user", util.RandomInt(1, 10), util.RandomUuid(), PapelAtendente, time.Minute)
			},
			leitor:    leitorFalso{usuario: readmodel.Usuario{Ativo: false}, err: nil},
			consultas: 1,
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusForbidden, recorder.Code)
			},
		},
	}

	for i := range testCases {
		tc := testCases[i]
		t.Run(tc.name, func(t *testing.T) {
			leitor := tc.leitor

			router := gin.New()

			authPath := "/auth"
			router.GET(
				authPath,
				Auth(tokenMaker, &leitor),
				func(ctx *gin.Context) {
					ctx.JSON(http.StatusOK, gin.H{})
				},
			)

			recorder := httptest.NewRecorder()
			request, err := http.NewRequest(http.MethodGet, authPath, nil)
			require.NoError(t, err)

			tc.setupAuth(t, request, tokenMaker)
			router.ServeHTTP(recorder, request)
			tc.checkResponse(t, recorder)
			require.Equal(t, tc.consultas, leitor.chamadas)
		})
	}
}

func TestRequireRoleMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	testCases := []struct {
		name          string
		papeis        []string
		setupContext  func(ctx *gin.Context)
		checkResponse func(t *testing.T, recorder *httptest.ResponseRecorder)
	}{
		{
			name:   "AdminAlwaysPasses",
			papeis: []string{PapelMecanico},
			setupContext: func(ctx *gin.Context) {
				ctx.Set(CurrentUserKey, readmodel.Usuario{Papel: PapelAdministrador})
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name:   "AdminOnlyRoute",
			papeis: nil,
			setupContext: func(ctx *gin.Context) {
				ctx.Set(CurrentUserKey, readmodel.Usuario{Papel: PapelAdministrador})
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name:   "MatchingRole",
			papeis: []string{PapelAtendente, PapelMecanico},
			setupContext: func(ctx *gin.Context) {
				ctx.Set(CurrentUserKey, readmodel.Usuario{Papel: PapelMecanico})
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusOK, recorder.Code)
			},
		},
		{
			name:   "OtherRole",
			papeis: []string{PapelMecanico},
			setupContext: func(ctx *gin.Context) {
				ctx.Set(CurrentUserKey, readmodel.Usuario{Papel: PapelAtendente})
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusForbidden, recorder.Code)
			},
		},
		{
			name:   "NonAdminOnAdminOnlyRoute",
			papeis: nil,
			setupContext: func(ctx *gin.Context) {
				ctx.Set(CurrentUserKey, readmodel.Usuario{Papel: PapelAtendente})
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusForbidden, recorder.Code)
			},
		},
		{
			name:         "NoCurrentUser",
			papeis:       []string{PapelAtendente},
			setupContext: func(ctx *gin.Context) {},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusForbidden, recorder.Code)
			},
		},
		{
			name:   "WrongUserType",
			papeis: []string{PapelAtendente},
			setupContext: func(ctx *gin.Context) {
				ctx.Set(CurrentUserKey, "not a user")
			},
			checkResponse: func(t *testing.T, recorder *httptest.ResponseRecorder) {
				require.Equal(t, http.StatusForbidden, recorder.Code)
			},
		},
	}

	for i := range testCases {
		tc := testCases[i]
		t.Run(tc.name, func(t *testing.T) {
			router := gin.New()

			path := "/restrito"
			router.GET(
				path,
				func(ctx *gin.Context) {
					tc.setupContext(ctx)
					ctx.Next()
				},
				RequireRole(tc.papeis...),
				func(ctx *gin.Context) {
					ctx.JSON(http.StatusOK, gin.H{})
				},
			)

			recorder := httptest.NewRecorder()
			request, err := http.NewRequest(http.MethodGet, path, nil)
			require.NoError(t, err)

			router.ServeHTTP(recorder, request)
			tc.checkResponse(t, recorder)
		})
	}
}
