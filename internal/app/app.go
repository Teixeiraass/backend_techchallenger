// Package app é a raiz de composição: o único lugar que conhece ao mesmo
// tempo os casos de uso (internal/service), os adaptadores de saída
// (internal/repository, notification, token) e o adaptador de entrada
// (internal/handler). Daqui para dentro as dependências só apontam para as
// portas.
package app

import (
	"fmt"

	db "github.com/Teixeiraass/backend_techchallenger/db/sqlc"
	"github.com/Teixeiraass/backend_techchallenger/internal/eventos"
	"github.com/Teixeiraass/backend_techchallenger/internal/handler"
	"github.com/Teixeiraass/backend_techchallenger/internal/repository"
	"github.com/Teixeiraass/backend_techchallenger/internal/service"
	"github.com/Teixeiraass/backend_techchallenger/notification"
	"github.com/Teixeiraass/backend_techchallenger/token"
	"github.com/Teixeiraass/backend_techchallenger/util"
)

// NovoServidor liga os adaptadores às portas, cria os casos de uso, assina as
// políticas de notificação no despachante e devolve o servidor HTTP pronto.
func NovoServidor(config util.Config, store db.Store, despachante *eventos.Despachante, remetente notification.Sender) (*handler.Server, error) {
	tokenMaker, err := token.NewMaker(config.TokenType, config.TokenSymmetricKey)
	if err != nil {
		return nil, fmt.Errorf("cannot create token maker: %w", err)
	}

	servicos, uow := MontarServicos(config, store, tokenMaker, despachante)

	// As políticas do event storming (avisar o cliente, pedir reposição ao
	// administrador) reagem aos eventos publicados depois do commit.
	politicas := service.NovasPoliticas(uow.Leitura().Catalogo(), remetente, config)
	service.AssinarPoliticas(despachante, politicas)

	return handler.NewServer(tokenMaker, config.WebhookOrcamentoToken, servicos), nil
}

// MontarServicos cria os casos de uso sobre os adaptadores sqlc. Os comandos
// da OS e do estoque passam pela unidade de trabalho; os cadastros e as
// consultas recebem direto a porta de que precisam.
func MontarServicos(config util.Config, store db.Store, tokenMaker token.Maker, eventos service.Publicador) (handler.Servicos, service.UnidadeDeTrabalho) {
	uow := repository.NewUnidadeDeTrabalho(store)
	clientes := repository.NewClienteRepositorio(store)

	servicos := handler.Servicos{
		Usuario:      service.NewUsuarioService(repository.NewUsuarioRepositorio(store), repository.NewSessaoRepositorio(store), tokenMaker, config),
		Cliente:      service.NewClienteService(clientes),
		Veiculo:      service.NewVeiculoService(repository.NewVeiculoRepositorio(store), clientes),
		Servico:      service.NewServicoService(repository.NewServicoRepositorio(store)),
		Peca:         service.NewPecaService(uow, repository.NewConsultaEstoque(store), eventos),
		OrdemServico: service.NewOrdemServicoService(uow, repository.NewConsultaOrdensServico(store), clientes, eventos),
	}
	return servicos, uow
}

// RemetenteDeEmail escolhe o adaptador da porta notification.Sender: com
// SMTP_HOST configurado os avisos saem por e-mail de verdade; sem ele, ficam
// só registrados no log (desenvolvimento sem servidor de e-mail).
func RemetenteDeEmail(config util.Config) (notification.Sender, error) {
	if config.SMTPHost == "" {
		return notification.NewLogSender(), nil
	}
	return notification.NewSMTPSender(notification.SMTPConfig{
		Host:      config.SMTPHost,
		Porta:     config.SMTPPort,
		Usuario:   config.SMTPUsername,
		Senha:     config.SMTPPassword,
		Remetente: config.EmailFrom,
	})
}
