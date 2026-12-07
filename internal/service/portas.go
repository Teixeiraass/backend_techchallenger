package service

import (
	"context"
	"time"

	"github.com/Teixeiraass/backend_techchallenger/internal/domain"
	"github.com/Teixeiraass/backend_techchallenger/internal/domain/estoque"
	"github.com/Teixeiraass/backend_techchallenger/internal/domain/ordemservico"
	"github.com/Teixeiraass/backend_techchallenger/internal/readmodel"
	"github.com/google/uuid"
)

// Portas da camada de aplicação. Os casos de uso só conhecem estas
// interfaces; a implementação com sqlc fica em internal/repository e é
// injetada na raiz de composição (internal/app).

// UnidadeDeTrabalho abre uma transação e entrega os repositórios ligados a
// ela. Tudo o que fn grava é confirmado junto ou desfeito junto.
type UnidadeDeTrabalho interface {
	Executar(ctx context.Context, fn func(Repositorios) error) error
	// Leitura devolve os repositórios fora de transação, para consultas.
	Leitura() Repositorios
}

// Repositorios agrupa as portas usadas pelos casos de uso.
type Repositorios interface {
	OrdemServico() ordemservico.Repositorio
	Pecas() estoque.Repositorio
	Catalogo() Catalogo
	// Clientes e Veiculos permitem cadastrar, na transação da OS, o cliente
	// e o veículo que chegam com os dados completos na abertura.
	Clientes() ClienteRepositorio
	Veiculos() VeiculoRepositorio
}

// Publicador entrega os eventos de domínio às políticas assinadas. Os
// serviços publicam depois do commit da transação: uma política nunca reage
// a um estado que acabou desfeito, e a falha de um handler não desfaz a
// operação (internal/eventos).
type Publicador interface {
	Publicar(ctx context.Context, eventos []domain.Evento)
}

// Catalogo é a leitura dos outros contextos que a OS precisa: cadastro
// (cliente e veículo) e serviços do catálogo. A OS guarda só os ids e copia
// o preço do serviço no momento da inclusão.
type Catalogo interface {
	Servico(ctx context.Context, servicoUUID uuid.UUID) (ordemservico.CatalogoServico, error)
	ClientePorDocumento(ctx context.Context, documento string) (readmodel.Cliente, error)
	ClientePorID(ctx context.Context, clienteID int64) (readmodel.Cliente, error)
	VeiculoPorPlaca(ctx context.Context, placa string) (readmodel.Veiculo, error)
	VeiculoPorID(ctx context.Context, veiculoID int64) (readmodel.Veiculo, error)
	HistoricoDaOS(ctx context.Context, osID int64) ([]readmodel.HistoricoStatus, error)
}

// Pagina é o recorte de uma listagem: quantas linhas ler e quantas pular.
type Pagina struct {
	Limite       int32
	Deslocamento int32
}

// ClienteRepositorio é a porta de persistência do cadastro de clientes. A
// implementação devolve os erros da aplicação (ErrClienteNaoEncontrado,
// ErrDocumentoDuplicado, ErrClienteEmUso), nunca os do driver do banco.
type ClienteRepositorio interface {
	Criar(ctx context.Context, novo NovoCliente) (readmodel.Cliente, error)
	PorUUID(ctx context.Context, clienteUUID uuid.UUID) (readmodel.Cliente, error)
	PorDocumento(ctx context.Context, documento string) (readmodel.Cliente, error)
	Listar(ctx context.Context, filtro FiltroClientes) ([]readmodel.Cliente, error)
	Atualizar(ctx context.Context, clienteUUID uuid.UUID, alteracao AlteracaoCliente) (readmodel.Cliente, error)
	Remover(ctx context.Context, clienteUUID uuid.UUID) error
}

// NovoCliente leva o documento já validado e normalizado pelo domínio.
type NovoCliente struct {
	Nome          string
	Documento     string
	TipoDocumento string
	Email         string
	Telefone      string
}

type AlteracaoCliente struct {
	Nome     string
	Email    string
	Telefone string
}

type FiltroClientes struct {
	Busca string
	Pagina
}

// VeiculoRepositorio é a porta de persistência do cadastro de veículos.
// Devolve ErrVeiculoNaoEncontrado, ErrPlacaDuplicada e ErrVeiculoEmUso.
type VeiculoRepositorio interface {
	// Criar devolve o veículo sem ClienteUUID: quem chama já conhece o dono.
	Criar(ctx context.Context, novo NovoVeiculo) (readmodel.Veiculo, error)
	PorUUID(ctx context.Context, veiculoUUID uuid.UUID) (readmodel.Veiculo, error)
	Listar(ctx context.Context, filtro FiltroVeiculos) ([]readmodel.Veiculo, error)
	// Atualizar devolve o veículo sem ClienteUUID, como Criar.
	Atualizar(ctx context.Context, veiculoUUID uuid.UUID, alteracao AlteracaoVeiculo) (readmodel.Veiculo, error)
	Remover(ctx context.Context, veiculoUUID uuid.UUID) error
}

// NovoVeiculo leva a placa já validada e normalizada pelo domínio.
type NovoVeiculo struct {
	ClienteID int64
	Placa     string
	Marca     string
	Modelo    string
	Ano       int32
}

type AlteracaoVeiculo struct {
	Placa  string
	Marca  string
	Modelo string
	Ano    int32
}

// FiltroVeiculos lista todos os veículos ou só os de um cliente (ClienteID).
type FiltroVeiculos struct {
	ClienteID *int64
	Pagina
}

// ServicoRepositorio é a porta de persistência do catálogo de serviços.
// Devolve ErrServicoNaoEncontrado e ErrServicoDuplicado.
type ServicoRepositorio interface {
	Criar(ctx context.Context, novo NovoServico) (readmodel.Servico, error)
	PorUUID(ctx context.Context, servicoUUID uuid.UUID) (readmodel.Servico, error)
	Listar(ctx context.Context, filtro FiltroServicos) ([]readmodel.Servico, error)
	Atualizar(ctx context.Context, servicoUUID uuid.UUID, alteracao AlteracaoServico) (readmodel.Servico, error)
	// Inativar tira o serviço do catálogo sem apagar o histórico das OS.
	Inativar(ctx context.Context, servicoUUID uuid.UUID) (readmodel.Servico, error)
}

type NovoServico struct {
	Nome                 string
	Descricao            string
	PrecoCentavos        int64
	TempoEstimadoMinutos int32
}

type AlteracaoServico struct {
	NovoServico
	Ativo bool
}

type FiltroServicos struct {
	Busca        string
	ApenasAtivos bool
	Pagina
}

// UsuarioRepositorio é a porta de persistência dos usuários internos da
// oficina (administrador, atendente e mecânico).
type UsuarioRepositorio interface {
	Criar(ctx context.Context, novo NovoUsuario) (readmodel.Usuario, error)
	PorUUID(ctx context.Context, usuarioUUID uuid.UUID) (readmodel.Usuario, error)
	// CredenciaisPorEmail é a única leitura que devolve o hash da senha; só o
	// login a usa.
	CredenciaisPorEmail(ctx context.Context, email string) (Credenciais, error)
	Listar(ctx context.Context, pagina Pagina) ([]readmodel.Usuario, error)
	DefinirAtivo(ctx context.Context, usuarioUUID uuid.UUID, ativo bool) (readmodel.Usuario, error)
}

type NovoUsuario struct {
	Nome      string
	Email     string
	HashSenha string
	Papel     string
}

// Credenciais junta o usuário ao hash da senha para a conferência do login.
type Credenciais struct {
	Usuario   readmodel.Usuario
	HashSenha string
}

// SessaoRepositorio guarda as sessões abertas no login: é por elas que o
// refresh token é conferido e revogado.
type SessaoRepositorio interface {
	Criar(ctx context.Context, sessao Sessao) error
	PorID(ctx context.Context, sessaoID uuid.UUID) (Sessao, error)
	Bloquear(ctx context.Context, sessaoID uuid.UUID) error
}

type Sessao struct {
	ID           uuid.UUID
	UsuarioID    int64
	RefreshToken string
	UserAgent    string
	IPCliente    string
	Bloqueada    bool
	ExpiraEm     time.Time
}

// Vale diz se a sessão ainda pode renovar o token de acesso de quem a apresenta.
func (s Sessao) Vale(usuarioID int64, refreshToken string, agora time.Time) bool {
	return !s.Bloqueada &&
		s.UsuarioID == usuarioID &&
		s.RefreshToken == refreshToken &&
		!agora.After(s.ExpiraEm)
}

// ConsultaEstoque é a porta de leitura das listagens de peças e do extrato
// de movimentos. Os comandos do estoque passam pelo estoque.Repositorio.
type ConsultaEstoque interface {
	Listar(ctx context.Context, filtro FiltroPecas) ([]estoque.Peca, error)
	// EstoqueBaixo lista as peças ativas com saldo no mínimo ou abaixo dele.
	EstoqueBaixo(ctx context.Context) ([]estoque.Peca, error)
	Movimentos(ctx context.Context, pecaID int64, pagina Pagina) ([]readmodel.MovimentoEstoque, error)
}

type FiltroPecas struct {
	ApenasAtivas bool
	Tipo         string
	Busca        string
	Pagina
}

// ConsultaOrdensServico é a porta de leitura da listagem administrativa e do
// relatório de tempo médio de execução. O detalhe de uma OS passa pelo
// ordemservico.Repositorio.
type ConsultaOrdensServico interface {
	Listar(ctx context.Context, filtro FiltroOrdensServico) ([]readmodel.OrdemServicoResumo, error)
	TempoMedio(ctx context.Context, periodo Periodo) (readmodel.TempoMedioExecucao, error)
	TempoMedioPorServico(ctx context.Context, periodo Periodo) ([]readmodel.TempoMedioServico, error)
}

type FiltroOrdensServico struct {
	// Status vazio lista a fila de trabalho: só as OS em andamento, sem as
	// finalizadas e entregues.
	Status string
	// ClienteID nulo lista as OS de todos os clientes.
	ClienteID *int64
	Pagina
}

// Periodo recorta o relatório: Inicio é inclusivo e Fim é exclusivo. Um
// limite nulo deixa aquele lado aberto.
type Periodo struct {
	Inicio *time.Time
	Fim    *time.Time
}
