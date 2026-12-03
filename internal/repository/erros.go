package repository

import (
	"database/sql"
	"errors"

	"github.com/lib/pq"
)

// Tradução dos erros do PostgreSQL. Só os adaptadores conhecem o driver: as
// portas devolvem os erros da aplicação e do domínio.

// naoEncontrado troca sql.ErrNoRows pelo erro do recurso.
func naoEncontrado(err error, alvo error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return alvo
	}
	return err
}

func violaUnicidade(err error) bool {
	return temCodigoPostgres(err, "unique_violation")
}

func violaChaveEstrangeira(err error) bool {
	return temCodigoPostgres(err, "foreign_key_violation")
}

func temCodigoPostgres(err error, nome string) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code.Name() == nome
}
