package tarefas

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"ritmo/internal/metas"
)

func itemHoje(t *tarefaBanco, registros metas.Registros, hoje time.Time) itemHojeJSON {
	chave := metas.FormatarData(hoje)
	total, tem := registros[chave]
	item := itemHojeJSON{
		ID:                 t.ID,
		Nome:               t.Nome,
		Tipo:               t.Tipo,
		Registro:           t.Registro,
		Unidade:            t.Unidade,
		Prazo:              textoData(t.Prazo),
		Concluida:          t.ConcluidaEm != nil,
		TotalHoje:          total,
		TemLancamentosHoje: tem,
	}
	if t.Registro == metas.RegistroFiz {
		if t.Tipo == metas.TipoUnica {
			item.FeitoHoje = t.ConcluidaEm != nil
		} else {
			item.FeitoHoje = tem
		}
	}
	return item
}

func (s *servico) hoje(w http.ResponseWriter, r *http.Request) {
	hoje, err := hojeDe(r)
	if err != nil {
		falhar(w, err)
		return
	}
	lista, err := carregarTarefas(r.Context(), s.pool, 0)
	if err != nil {
		falhar(w, err)
		return
	}
	registros, err := carregarRegistros(r.Context(), s.pool, idsDe(lista))
	if err != nil {
		falhar(w, err)
		return
	}
	resposta := hojeJSON{Tarefas: []itemHojeJSON{}, Outras: []itemHojeJSON{}}
	for _, t := range lista {
		item := itemHoje(t, registros[t.ID], hoje)
		switch t.Tipo {
		case metas.TipoDiaria:
			resposta.Tarefas = append(resposta.Tarefas, item)
		case metas.TipoDiasFixos:
			if metas.Agendada(t.calculo(), hoje) {
				resposta.Tarefas = append(resposta.Tarefas, item)
			} else {
				resposta.Outras = append(resposta.Outras, item)
			}
		case metas.TipoUnica:
			switch {
			case t.ConcluidaEm != nil:
				if t.ConcluidaEm.Equal(hoje) {
					resposta.Tarefas = append(resposta.Tarefas, item)
				}
			case t.atrasada(hoje):
				resposta.Atrasadas++
			default:
				resposta.Tarefas = append(resposta.Tarefas, item)
			}
		}
	}
	responder(w, http.StatusOK, resposta)
}

func (s *servico) listar(w http.ResponseWriter, r *http.Request) {
	hoje, err := hojeDe(r)
	if err != nil {
		falhar(w, err)
		return
	}
	lista, err := carregarTarefas(r.Context(), s.pool, 0)
	if err != nil {
		falhar(w, err)
		return
	}
	resposta := []tarefaJSON{}
	for _, t := range lista {
		resposta = append(resposta, paraTarefaJSON(t, hoje))
	}
	responder(w, http.StatusOK, resposta)
}

func (s *servico) criar(w http.ResponseWriter, r *http.Request) {
	hoje, err := hojeDe(r)
	if err != nil {
		falhar(w, err)
		return
	}
	var entrada entradaTarefa
	if err := lerCorpo(r, &entrada); err != nil {
		falhar(w, err)
		return
	}
	v, err := validarTarefa(entrada, hoje, nil)
	if err != nil {
		falhar(w, err)
		return
	}
	var criada *tarefaBanco
	err = pgx.BeginFunc(r.Context(), s.pool, func(tx pgx.Tx) error {
		var id int64
		var unidade *string
		if v.Registro == metas.RegistroQuantidade {
			unidade = &v.Unidade
		}
		err := tx.QueryRow(r.Context(), `
			INSERT INTO tarefas (nome, tipo, registro, unidade, prazo, criada_em)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id`, v.Nome, v.Tipo, v.Registro, unidade, v.Prazo, hoje).Scan(&id)
		if err != nil {
			return err
		}
		nova := &tarefaBanco{ID: id, Tipo: v.Tipo}
		if err := aplicarDias(r.Context(), tx, nova, v.Dias, hoje); err != nil {
			return err
		}
		if err := aplicarMeta(r.Context(), tx, id, nil, v.Meta, hoje); err != nil {
			return err
		}
		criada, err = carregarTarefa(r.Context(), tx, id)
		return err
	})
	if err != nil {
		falhar(w, err)
		return
	}
	responder(w, http.StatusCreated, paraTarefaJSON(criada, hoje))
}

func (s *servico) editar(w http.ResponseWriter, r *http.Request) {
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
	var entrada entradaTarefa
	if err := lerCorpo(r, &entrada); err != nil {
		falhar(w, err)
		return
	}
	var editada *tarefaBanco
	err = pgx.BeginFunc(r.Context(), s.pool, func(tx pgx.Tx) error {
		t, err := carregarTarefa(r.Context(), tx, id)
		if err != nil {
			return err
		}
		if t == nil {
			return erroNaoEncontrada
		}
		if (entrada.Tipo != "" && entrada.Tipo != t.Tipo) || (entrada.Registro != "" && entrada.Registro != t.Registro) {
			return erroValidacao("Tipo e forma de registro não podem ser alterados.")
		}
		entrada.Tipo = t.Tipo
		entrada.Registro = t.Registro
		v, err := validarTarefa(entrada, hoje, t)
		if err != nil {
			return err
		}
		var unidade *string
		if v.Registro == metas.RegistroQuantidade {
			unidade = &v.Unidade
		}
		_, err = tx.Exec(r.Context(), `
			UPDATE tarefas SET nome = $2, unidade = $3, prazo = $4
			WHERE id = $1`, id, v.Nome, unidade, v.Prazo)
		if err != nil {
			return err
		}
		if err := aplicarDias(r.Context(), tx, t, v.Dias, hoje); err != nil {
			return err
		}
		if err := aplicarMeta(r.Context(), tx, id, t.metaAtual(), v.Meta, hoje); err != nil {
			return err
		}
		editada, err = carregarTarefa(r.Context(), tx, id)
		return err
	})
	if err != nil {
		falhar(w, err)
		return
	}
	responder(w, http.StatusOK, paraTarefaJSON(editada, hoje))
}

func (s *servico) excluir(w http.ResponseWriter, r *http.Request) {
	id, err := idDe(r, "id")
	if err != nil {
		falhar(w, err)
		return
	}
	tag, err := s.pool.Exec(r.Context(), `
		UPDATE tarefas SET excluida_em = now()
		WHERE id = $1 AND excluida_em IS NULL`, id)
	if err != nil {
		falhar(w, err)
		return
	}
	if tag.RowsAffected() == 0 {
		falhar(w, erroNaoEncontrada)
		return
	}
	responder(w, http.StatusNoContent, nil)
}

func (s *servico) atrasadas(w http.ResponseWriter, r *http.Request) {
	hoje, err := hojeDe(r)
	if err != nil {
		falhar(w, err)
		return
	}
	lista, err := carregarTarefas(r.Context(), s.pool, 0)
	if err != nil {
		falhar(w, err)
		return
	}
	resposta := []atrasadaJSON{}
	for _, t := range lista {
		if t.atrasada(hoje) {
			resposta = append(resposta, atrasadaJSON{ID: t.ID, Nome: t.Nome, Prazo: metas.FormatarData(*t.Prazo)})
		}
	}
	responder(w, http.StatusOK, resposta)
}

func (s *servico) tarefaUnica(ctx context.Context, c consultor, id int64) (*tarefaBanco, error) {
	t, err := carregarTarefa(ctx, c, id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, erroNaoEncontrada
	}
	if t.Tipo != metas.TipoUnica {
		return nil, erroValidacao("Só tarefas únicas têm prazo e conclusão.")
	}
	return t, nil
}

func (s *servico) mudarPrazo(w http.ResponseWriter, r *http.Request) {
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
	var entrada entradaPrazo
	if err := lerCorpo(r, &entrada); err != nil {
		falhar(w, err)
		return
	}
	prazo, err := metas.LerData(entrada.Prazo)
	if err != nil {
		falhar(w, erroValidacao("Prazo inválido."))
		return
	}
	if prazo.Before(hoje) {
		falhar(w, erroValidacao("O prazo precisa ser hoje ou depois."))
		return
	}
	err = pgx.BeginFunc(r.Context(), s.pool, func(tx pgx.Tx) error {
		if _, err := s.tarefaUnica(r.Context(), tx, id); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `UPDATE tarefas SET prazo = $2 WHERE id = $1`, id, prazo); err != nil {
			return err
		}
		return atualizarDataFinalDaMeta(r.Context(), tx, id, &prazo)
	})
	if err != nil {
		falhar(w, err)
		return
	}
	responder(w, http.StatusNoContent, nil)
}

func (s *servico) concluir(w http.ResponseWriter, r *http.Request) {
	s.definirConclusao(w, r, true)
}

func (s *servico) desfazerConclusao(w http.ResponseWriter, r *http.Request) {
	s.definirConclusao(w, r, false)
}

func (s *servico) definirConclusao(w http.ResponseWriter, r *http.Request, concluir bool) {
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
	t, err := s.tarefaUnica(r.Context(), s.pool, id)
	if err != nil {
		falhar(w, err)
		return
	}
	var data *time.Time
	if concluir {
		if t.ConcluidaEm != nil {
			responder(w, http.StatusNoContent, nil)
			return
		}
		data = &hoje
	}
	if _, err := s.pool.Exec(r.Context(), `UPDATE tarefas SET concluida_em = $2 WHERE id = $1`, id, data); err != nil {
		falhar(w, err)
		return
	}
	responder(w, http.StatusNoContent, nil)
}
