// Package integration exercises the main flows through the real HTTP router
// and a real PostgreSQL database (the one configured in app.env/DB_SOURCE,
// with the migrations applied). Skipped with -short or without a database.
package integration

import (
	"context"
	"database/sql"
	"flag"
	"log"
	"os"
	"sync"
	"testing"

	db "github.com/Teixeiraass/backend_techchallenger/db/sqlc"
	"github.com/Teixeiraass/backend_techchallenger/internal/app"
	"github.com/Teixeiraass/backend_techchallenger/internal/eventos"
	"github.com/Teixeiraass/backend_techchallenger/notification"
	"github.com/Teixeiraass/backend_techchallenger/util"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

// chaveWebhook é a chave de integração usada pelos testes do webhook.
const chaveWebhook = "chave-integracao-de-teste"

var (
	testRouter      *gin.Engine
	testDespachante *eventos.Despachante
	testStore       db.Store
	// testEmails grava os e-mails que as políticas mandariam.
	testEmails = &caixaDeSaida{}
)

// caixaDeSaida é o adaptador de e-mail dos testes: guarda as mensagens em
// memória, sem enviar nada.
type caixaDeSaida struct {
	mu        sync.Mutex
	mensagens []notification.Message
}

func (c *caixaDeSaida) Send(_ context.Context, msg notification.Message) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.mensagens = append(c.mensagens, msg)
	return nil
}

// assuntosPara devolve, na ordem de envio, os assuntos dos e-mails mandados
// para um destinatário.
func (c *caixaDeSaida) assuntosPara(destinatario string) []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	assuntos := []string{}
	for _, msg := range c.mensagens {
		if msg.To == destinatario {
			assuntos = append(assuntos, msg.Subject)
		}
	}
	return assuntos
}

func TestMain(m *testing.M) {
	flag.Parse()
	if testing.Short() || os.Getenv("SKIP_DB_TESTS") == "true" {
		log.Println("skipping integration tests")
		os.Exit(0)
	}

	gin.SetMode(gin.TestMode)

	config, err := util.LoadConfig("../..")
	if err != nil {
		log.Fatal("cannot load config:", err)
	}
	if config.TokenSymmetricKey == "" {
		config.TokenSymmetricKey = util.RandomString(32)
	}

	config.WebhookOrcamentoToken = chaveWebhook

	conn, err := sql.Open(config.DBDriver, config.DBSource)
	if err != nil {
		log.Fatal("cannot connect to db:", err)
	}
	if err := conn.Ping(); err != nil {
		log.Println("skipping integration tests, database not reachable:", err)
		os.Exit(0)
	}

	// As políticas reais (notificação, reposição) ficam assinadas com um
	// sender que só registra; os testes de eventos assinam handlers próprios.
	testDespachante = eventos.NovoDespachante()
	server, err := app.NovoServidor(config, db.NewStore(conn), testDespachante, testEmails)
	if err != nil {
		log.Fatal("cannot create server:", err)
	}
	testRouter = server.Router()
	testStore = db.NewStore(conn)

	os.Exit(m.Run())
}
