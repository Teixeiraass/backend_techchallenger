// Package arquitetura guarda as regras de dependência da arquitetura
// hexagonal como teste: se alguém importar o banco ou o framework HTTP de
// dentro do domínio ou dos casos de uso, o build de testes quebra e aponta o
// arquivo.
package arquitetura

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const modulo = "github.com/Teixeiraass/backend_techchallenger/"

// Pacotes de infraestrutura que as camadas de dentro não podem conhecer.
var (
	banco = []string{
		modulo + "db/",
		modulo + "internal/repository",
		"database/sql",
		"github.com/lib/pq",
	}
	http = []string{
		"net/http",
		"github.com/gin-gonic/gin",
		modulo + "internal/handler",
		modulo + "internal/routes",
		modulo + "internal/middleware",
	}
)

// regra descreve o que uma camada pode importar. Em `so`, quando preenchido,
// entram os únicos pacotes do módulo permitidos; `nunca` vale para qualquer
// import (do módulo ou de fora).
type regra struct {
	camada string
	dir    string
	so     []string
	nunca  []string
}

var regras = []regra{
	{
		camada: "domínio",
		dir:    "domain",
		so:     []string{"internal/domain"},
		nunca:  append(append([]string{}, banco...), http...),
	},
	{
		camada: "read models",
		dir:    "readmodel",
		so:     []string{},
		nunca:  append(append([]string{}, banco...), http...),
	},
	{
		camada: "eventos",
		dir:    "eventos",
		so:     []string{"internal/domain"},
		nunca:  append(append([]string{}, banco...), http...),
	},
	{
		camada: "DTOs dos casos de uso",
		dir:    "dto",
		so:     []string{"internal/domain", "internal/readmodel"},
		nunca:  append(append([]string{}, banco...), http...),
	},
	{
		camada: "aplicação (casos de uso e portas)",
		dir:    "service",
		so:     []string{"internal/domain", "internal/readmodel", "internal/dto", "internal/eventos", "notification", "token", "util"},
		nunca:  append(append([]string{}, banco...), http...),
	},
	{
		camada: "adaptador HTTP (handlers)",
		dir:    "handler",
		nunca:  banco,
	},
	{
		camada: "adaptador HTTP (rotas)",
		dir:    "routes",
		nunca:  append(append([]string{}, banco...), modulo+"internal/service"),
	},
	{
		camada: "adaptador HTTP (middleware)",
		dir:    "middleware",
		nunca:  append(append([]string{}, banco...), modulo+"internal/service"),
	},
}

func TestDependenciasEntreCamadas(t *testing.T) {
	for _, r := range regras {
		t.Run(r.camada, func(t *testing.T) {
			importacoes := importacoesDe(t, filepath.Join("..", r.dir))
			require.NotEmpty(t, importacoes, "nenhum arquivo Go encontrado em internal/%s", r.dir)

			for arquivo, pacotes := range importacoes {
				for _, pacote := range pacotes {
					for _, proibido := range r.nunca {
						require.Falsef(t, strings.HasPrefix(pacote, proibido),
							"%s: a camada de %s não pode importar %s", arquivo, r.camada, pacote)
					}
					if r.so == nil || !strings.HasPrefix(pacote, modulo) {
						continue
					}
					require.Truef(t, permitido(pacote, r.so),
						"%s: a camada de %s só pode importar %v do módulo, mas importa %s", arquivo, r.camada, r.so, pacote)
				}
			}
		})
	}
}

func permitido(pacote string, so []string) bool {
	for _, prefixo := range so {
		if strings.HasPrefix(pacote, modulo+prefixo) {
			return true
		}
	}
	return false
}

// importacoesDe lê os imports de todos os arquivos Go de produção (não os de
// teste) sob dir, por arquivo.
func importacoesDe(t *testing.T, dir string) map[string][]string {
	t.Helper()
	resultado := map[string][]string{}
	fset := token.NewFileSet()

	err := filepath.WalkDir(dir, func(caminho string, entrada os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entrada.IsDir() || !strings.HasSuffix(caminho, ".go") || strings.HasSuffix(caminho, "_test.go") {
			return nil
		}
		arquivo, err := parser.ParseFile(fset, caminho, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range arquivo.Imports {
			pacote, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return err
			}
			resultado[caminho] = append(resultado[caminho], pacote)
		}
		if _, ok := resultado[caminho]; !ok {
			resultado[caminho] = nil
		}
		return nil
	})
	require.NoError(t, err)
	return resultado
}
