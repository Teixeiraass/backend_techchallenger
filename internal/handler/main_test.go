package handler

import (
	"os"
	"testing"
	"time"

	db "github.com/Teixeiraass/backend_techchallenger/db/sqlc"
	"github.com/Teixeiraass/backend_techchallenger/internal/eventos"
	"github.com/Teixeiraass/backend_techchallenger/internal/repository"
	"github.com/Teixeiraass/backend_techchallenger/internal/service"
	"github.com/Teixeiraass/backend_techchallenger/token"
	"github.com/Teixeiraass/backend_techchallenger/util"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// chaveWebhookTeste é a chave de integração dos servidores de teste.
const chaveWebhookTeste = "chave-de-teste"

// newTestServer monta o servidor sobre o store de teste com os adaptadores
// reais, como internal/app faz (o pacote app importa este, então não pode ser
// usado daqui). Os testes de handler exercitam do HTTP até o mock do banco.
func newTestServer(t *testing.T, store db.Store) *Server {
	return newTestServerComConfig(t, store, util.Config{
		TokenSymmetricKey:     util.RandomString(32),
		AccessTokenDuration:   time.Minute,
		WebhookOrcamentoToken: chaveWebhookTeste,
	})
}

func newTestServerComConfig(t *testing.T, store db.Store, config util.Config) *Server {
	tokenMaker, err := token.NewMaker(config.TokenType, config.TokenSymmetricKey)
	require.NoError(t, err)

	despachante := eventos.NovoDespachante()
	uow := repository.NewUnidadeDeTrabalho(store)
	clientes := repository.NewClienteRepositorio(store)

	return NewServer(tokenMaker, config.WebhookOrcamentoToken, Servicos{
		Usuario:      service.NewUsuarioService(repository.NewUsuarioRepositorio(store), repository.NewSessaoRepositorio(store), tokenMaker, config),
		Cliente:      service.NewClienteService(clientes),
		Veiculo:      service.NewVeiculoService(repository.NewVeiculoRepositorio(store), clientes),
		Servico:      service.NewServicoService(repository.NewServicoRepositorio(store)),
		Peca:         service.NewPecaService(uow, repository.NewConsultaEstoque(store), despachante),
		OrdemServico: service.NewOrdemServicoService(uow, repository.NewConsultaOrdensServico(store), clientes, despachante),
	})
}

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)

	os.Exit(m.Run())
}
