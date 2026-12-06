package handler

import (
	"github.com/Teixeiraass/backend_techchallenger/internal/routes"
	"github.com/Teixeiraass/backend_techchallenger/internal/service"
	"github.com/Teixeiraass/backend_techchallenger/token"
	"github.com/gin-gonic/gin"
)

// Server é o adaptador HTTP: traduz requisições em chamadas aos casos de uso
// e as respostas deles em JSON. Não conhece banco nem cria dependências; os
// casos de uso chegam prontos de internal/app.
type Server struct {
	tokenMaker          token.Maker
	router              *gin.Engine
	UsuarioService      service.UsuarioService
	ClienteService      service.ClienteService
	VeiculoService      service.VeiculoService
	ServicoService      service.ServicoService
	PecaService         service.PecaService
	OrdemServicoService service.OrdemServicoService
}

// Servicos reúne os casos de uso que o servidor HTTP expõe.
type Servicos struct {
	Usuario      service.UsuarioService
	Cliente      service.ClienteService
	Veiculo      service.VeiculoService
	Servico      service.ServicoService
	Peca         service.PecaService
	OrdemServico service.OrdemServicoService
}

// NewServer recebe os casos de uso e o que autentica as chamadas: o token
// dos usuários internos e a chave de integração dos webhooks.
func NewServer(tokenMaker token.Maker, chaveDeIntegracao string, servicos Servicos) *Server {
	server := &Server{
		tokenMaker:          tokenMaker,
		UsuarioService:      servicos.Usuario,
		ClienteService:      servicos.Cliente,
		VeiculoService:      servicos.Veiculo,
		ServicoService:      servicos.Servico,
		PecaService:         servicos.Peca,
		OrdemServicoService: servicos.OrdemServico,
	}
	server.router = routes.Setup(routes.Acesso{
		TokenMaker:        tokenMaker,
		Usuarios:          servicos.Usuario,
		ChaveDeIntegracao: chaveDeIntegracao,
	}, server)
	return server
}

func (server *Server) Start(address string) error {
	return server.router.Run(address)
}

// Router expõe o engine do gin (usado pelos testes de integração).
func (server *Server) Router() *gin.Engine {
	return server.router
}
