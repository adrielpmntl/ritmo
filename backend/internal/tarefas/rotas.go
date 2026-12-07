package tarefas

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

type servico struct {
	pool *pgxpool.Pool
}

func Registrar(mux *http.ServeMux, pool *pgxpool.Pool) {
	s := &servico{pool: pool}
	mux.HandleFunc("GET /api/hoje", s.hoje)
	mux.HandleFunc("GET /api/tarefas", s.listar)
	mux.HandleFunc("POST /api/tarefas", s.criar)
	mux.HandleFunc("PUT /api/tarefas/{id}", s.editar)
	mux.HandleFunc("DELETE /api/tarefas/{id}", s.excluir)
	mux.HandleFunc("GET /api/atrasadas", s.atrasadas)
	mux.HandleFunc("PUT /api/tarefas/{id}/prazo", s.mudarPrazo)
	mux.HandleFunc("POST /api/tarefas/{id}/conclusao", s.concluir)
	mux.HandleFunc("DELETE /api/tarefas/{id}/conclusao", s.desfazerConclusao)
	mux.HandleFunc("GET /api/tarefas/{id}/registros", s.lancamentos)
	mux.HandleFunc("POST /api/tarefas/{id}/registros", s.registrar)
	mux.HandleFunc("DELETE /api/tarefas/{id}/registros", s.desmarcar)
	mux.HandleFunc("DELETE /api/registros/{id}", s.apagarLancamento)
	mux.HandleFunc("GET /api/progresso", s.progresso)
	mux.HandleFunc("GET /api/calendario/{id}", s.calendario)
}
