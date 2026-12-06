package tarefas

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

type servico struct {
	pool *pgxpool.Pool
}

func Registrar(mux *http.ServeMux, pool *pgxpool.Pool) {
	_ = &servico{pool: pool}
}
