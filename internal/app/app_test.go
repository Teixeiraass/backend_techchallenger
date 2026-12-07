package app_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	mockdb "github.com/Teixeiraass/backend_techchallenger/db/mock"
	"github.com/Teixeiraass/backend_techchallenger/internal/app"
	"github.com/Teixeiraass/backend_techchallenger/internal/domain"
	"github.com/Teixeiraass/backend_techchallenger/internal/domain/estoque"
	"github.com/Teixeiraass/backend_techchallenger/internal/eventos"
	"github.com/Teixeiraass/backend_techchallenger/notification"
	"github.com/Teixeiraass/backend_techchallenger/util"
	"github.com/gin-gonic/gin"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

// remetente grava as mensagens que as políticas mandariam por e-mail.
type remetente struct {
	mensagens []notification.Message
}

func (r *remetente) Send(_ context.Context, msg notification.Message) error {
	r.mensagens = append(r.mensagens, msg)
	return nil
}

func configDeTeste() util.Config {
	return util.Config{
		TokenSymmetricKey:   util.RandomString(32),
		AccessTokenDuration: time.Minute,
		AdminNotificationTo: "admin@oficina.com",
	}
}

func TestNovoServidorRecusaChaveDeTokenInvalida(t *testing.T) {
	config := configDeTeste()
	config.TokenSymmetricKey = "curta"

	_, err := app.NovoServidor(config, nil, eventos.NovoDespachante(), &remetente{})
	require.Error(t, err)
}

func TestNovoServidorRegistraAsRotas(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := mockdb.NewMockStore(gomock.NewController(t))

	server, err := app.NovoServidor(configDeTeste(), store, eventos.NovoDespachante(), &remetente{})
	require.NoError(t, err)

	// Rota protegida sem token: o middleware responde antes de qualquer caso
	// de uso tocar o banco (o mock não espera chamada nenhuma).
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/clientes", nil)
	server.Router().ServeHTTP(recorder, request)
	require.Equal(t, http.StatusUnauthorized, recorder.Code)
}

func TestNovoServidorAssinaAsPoliticas(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := mockdb.NewMockStore(gomock.NewController(t))
	despachante := eventos.NovoDespachante()
	caixa := &remetente{}

	_, err := app.NovoServidor(configDeTeste(), store, despachante, caixa)
	require.NoError(t, err)

	// Um evento de estoque baixo publicado no despachante precisa chegar à
	// política que pede reposição ao administrador.
	despachante.Publicar(context.Background(), eventosDeEstoqueBaixo(t))
	require.Len(t, caixa.mensagens, 1)
	require.Equal(t, "admin@oficina.com", caixa.mensagens[0].To)
}

// eventosDeEstoqueBaixo produz, pelo próprio agregado, o evento de uma peça
// que ficou no estoque mínimo depois de um ajuste.
func eventosDeEstoqueBaixo(t *testing.T) []domain.Evento {
	peca := &estoque.Peca{ID: 1, Codigo: "FLT-1", Nome: "Filtro", Tipo: estoque.TipoPeca, Saldo: 10, EstoqueMinimo: 2, Ativa: true}
	_, err := peca.Ajustar(1, 1, "inventário")
	require.NoError(t, err)
	require.NotEmpty(t, peca.Eventos())
	return peca.Eventos()
}

func TestRemetenteDeEmail(t *testing.T) {
	// Sem servidor configurado, os avisos só vão para o log.
	semSMTP, err := app.RemetenteDeEmail(util.Config{})
	require.NoError(t, err)
	require.IsType(t, &notification.LogSender{}, semSMTP)

	comSMTP, err := app.RemetenteDeEmail(util.Config{SMTPHost: "smtp.exemplo.com", SMTPPort: 587, EmailFrom: "Oficina <oficina@exemplo.com>"})
	require.NoError(t, err)
	require.IsType(t, &notification.SMTPSender{}, comSMTP)

	// Configuração errada derruba a subida, em vez de falhar no primeiro e-mail.
	_, err = app.RemetenteDeEmail(util.Config{SMTPHost: "smtp.exemplo.com", EmailFrom: "sem-arroba"})
	require.Error(t, err)
}
