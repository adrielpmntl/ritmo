package servidor

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"ritmo/internal/tarefas"
)

func Novo(pool *pgxpool.Pool, dirWeb string) http.Handler {
	mux := http.NewServeMux()
	tarefas.Registrar(mux, pool)
	mux.Handle("/", http.FileServer(http.Dir(dirWeb)))
	return mux
}
