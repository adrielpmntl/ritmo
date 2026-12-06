package tarefas

import (
	"context"
	"net/http"
	"time"

	"ritmo/internal/metas"
)

func (s *servico) tarefaEditavel(ctx context.Context, id int64, hoje time.Time) (*tarefaBanco, error) {
	t, err := carregarTarefa(ctx, s.pool, id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, erroNaoEncontrada
	}
	if t.bloqueada(hoje) {
		return nil, erroBloqueada
	}
	if t.Tipo == metas.TipoUnica && t.Registro == metas.RegistroFiz {
		return nil, erroValidacao("Esta tarefa é marcada pela conclusão.")
	}
	return t, nil
}

func diaDe(texto string, hoje time.Time) (time.Time, error) {
	dia, err := metas.LerData(texto)
	if err != nil {
		return time.Time{}, erroValidacao("Dia inválido.")
	}
	if dia.After(hoje) {
		return time.Time{}, erroValidacao("Não é possível registrar dias futuros.")
	}
	return dia, nil
}

func (s *servico) lancamentos(w http.ResponseWriter, r *http.Request) {
	id, err := idDe(r, "id")
	if err != nil {
		falhar(w, err)
		return
	}
	dia, err := metas.LerData(r.URL.Query().Get("dia"))
	if err != nil {
		falhar(w, erroValidacao("Dia inválido."))
		return
	}
	linhas, err := s.pool.Query(r.Context(), `
		SELECT r.id, r.valor
		FROM registros r
		JOIN tarefas t ON t.id = r.tarefa_id
		WHERE r.tarefa_id = $1 AND r.data = $2 AND t.excluida_em IS NULL
		ORDER BY r.id`, id, dia)
	if err != nil {
		falhar(w, err)
		return
	}
	defer linhas.Close()
	resposta := []lancamentoJSON{}
	for linhas.Next() {
		var l lancamentoJSON
		if err := linhas.Scan(&l.ID, &l.Valor); err != nil {
			falhar(w, err)
			return
		}
		resposta = append(resposta, l)
	}
	if err := linhas.Err(); err != nil {
		falhar(w, err)
		return
	}
	responder(w, http.StatusOK, resposta)
}

func (s *servico) registrar(w http.ResponseWriter, r *http.Request) {
	hoje, err := hojeDe(r)
	if err != nil {
		falhar(w, err)
		return
	}
	id, err := idDe(r, "id")
	if err != nil {
		falhar(w, err)
		return
	}
	var entrada entradaRegistro
	if err := lerCorpo(r, &entrada); err != nil {
		falhar(w, err)
		return
	}
	dia, err := diaDe(entrada.Dia, hoje)
	if err != nil {
		falhar(w, err)
		return
	}
	t, err := s.tarefaEditavel(r.Context(), id, hoje)
	if err != nil {
		falhar(w, err)
		return
	}
	if t.Registro == metas.RegistroFiz {
		_, err = s.pool.Exec(r.Context(), `
			INSERT INTO registros (tarefa_id, data, valor)
			SELECT $1, $2, 1
			WHERE NOT EXISTS (SELECT 1 FROM registros WHERE tarefa_id = $1 AND data = $2)`, id, dia)
	} else {
		if !numeroValido(entrada.Valor) || entrada.Valor == 0 {
			falhar(w, erroValidacao("Informe um valor."))
			return
		}
		_, err = s.pool.Exec(r.Context(), `
			INSERT INTO registros (tarefa_id, data, valor) VALUES ($1, $2, $3)`, id, dia, entrada.Valor)
	}
	if err != nil {
		falhar(w, err)
		return
	}
	responder(w, http.StatusNoContent, nil)
}

func (s *servico) desmarcar(w http.ResponseWriter, r *http.Request) {
	hoje, err := hojeDe(r)
	if err != nil {
		falhar(w, err)
		return
	}
	id, err := idDe(r, "id")
	if err != nil {
		falhar(w, err)
		return
	}
	dia, err := diaDe(r.URL.Query().Get("dia"), hoje)
	if err != nil {
		falhar(w, err)
		return
	}
	t, err := s.tarefaEditavel(r.Context(), id, hoje)
	if err != nil {
		falhar(w, err)
		return
	}
	if t.Registro != metas.RegistroFiz {
		falhar(w, erroValidacao("Apague os lançamentos individualmente."))
		return
	}
	if _, err := s.pool.Exec(r.Context(), `DELETE FROM registros WHERE tarefa_id = $1 AND data = $2`, id, dia); err != nil {
		falhar(w, err)
		return
	}
	responder(w, http.StatusNoContent, nil)
}

func (s *servico) apagarLancamento(w http.ResponseWriter, r *http.Request) {
	hoje, err := hojeDe(r)
	if err != nil {
		falhar(w, err)
		return
	}
	id, err := idDe(r, "id")
	if err != nil {
		falhar(w, err)
		return
	}
	var tarefaID int64
	if err := s.pool.QueryRow(r.Context(), `SELECT tarefa_id FROM registros WHERE id = $1`, id).Scan(&tarefaID); err != nil {
		falhar(w, erroNaoEncontrada)
		return
	}
	if _, err := s.tarefaEditavel(r.Context(), tarefaID, hoje); err != nil {
		falhar(w, err)
		return
	}
	if _, err := s.pool.Exec(r.Context(), `DELETE FROM registros WHERE id = $1`, id); err != nil {
		falhar(w, err)
		return
	}
	responder(w, http.StatusNoContent, nil)
}
