package tarefas

import (
	"net/http"
	"time"

	"ritmo/internal/metas"
)

type ritmoJSON struct {
	Estado string  `json:"estado"`
	Faltam float64 `json:"faltam"`
	Dias   int     `json:"dias"`
	Inicio *string `json:"inicio"`
}

type itemProgressoJSON struct {
	TarefaID   int64     `json:"tarefaId"`
	Nome       string    `json:"nome"`
	Registro   string    `json:"registro"`
	Unidade    string    `json:"unidade"`
	MetaTipo   string    `json:"metaTipo"`
	Percentual float64   `json:"percentual"`
	Ritmo      ritmoJSON `json:"ritmo"`
}

type diaCalendarioJSON struct {
	Data     string   `json:"data"`
	Estado   string   `json:"estado"`
	Marcado  bool     `json:"marcado"`
	Valor    *float64 `json:"valor"`
	Clicavel bool     `json:"clicavel"`
}

type metaCalendarioJSON struct {
	Tipo       string  `json:"tipo"`
	Percentual float64 `json:"percentual"`
}

type tarefaCalendarioJSON struct {
	ID       int64  `json:"id"`
	Nome     string `json:"nome"`
	Tipo     string `json:"tipo"`
	Registro string `json:"registro"`
	Unidade  string `json:"unidade"`
}

type calendarioJSON struct {
	Tarefa    tarefaCalendarioJSON `json:"tarefa"`
	Mes       string               `json:"mes"`
	Dias      []diaCalendarioJSON  `json:"dias"`
	Meta      *metaCalendarioJSON  `json:"meta"`
	Bloqueado bool                 `json:"bloqueado"`
}

func (s *servico) progresso(w http.ResponseWriter, r *http.Request) {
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
	resposta := []itemProgressoJSON{}
	for _, t := range lista {
		m := t.metaAtual()
		if m == nil {
			continue
		}
		p := metas.Calcular(t.calculo(), m.Meta, registros[t.ID], hoje)
		resposta = append(resposta, itemProgressoJSON{
			TarefaID:   t.ID,
			Nome:       t.Nome,
			Registro:   t.Registro,
			Unidade:    t.Unidade,
			MetaTipo:   m.Tipo,
			Percentual: p.Percentual,
			Ritmo: ritmoJSON{
				Estado: p.Ritmo.Estado,
				Faltam: p.Ritmo.Faltam,
				Dias:   p.Ritmo.Dias,
				Inicio: textoData(p.Ritmo.Inicio),
			},
		})
	}
	responder(w, http.StatusOK, resposta)
}

func (s *servico) calendario(w http.ResponseWriter, r *http.Request) {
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
	mes, err := time.ParseInLocation("2006-01", r.URL.Query().Get("mes"), time.UTC)
	if err != nil {
		falhar(w, erroValidacao("Mês inválido."))
		return
	}
	t, err := carregarTarefa(r.Context(), s.pool, id)
	if err != nil {
		falhar(w, err)
		return
	}
	if t == nil {
		falhar(w, erroNaoEncontrada)
		return
	}
	todos, err := carregarRegistros(r.Context(), s.pool, []int64{id})
	if err != nil {
		falhar(w, err)
		return
	}
	registros := todos[id]
	calculo := t.calculo()
	listaMetas := t.todasAsMetas()
	metaDoMes := metas.MetaDoMes(listaMetas, mes)
	bloqueado := t.bloqueada(hoje)

	resposta := calendarioJSON{
		Tarefa: tarefaCalendarioJSON{
			ID:       t.ID,
			Nome:     t.Nome,
			Tipo:     t.Tipo,
			Registro: t.Registro,
			Unidade:  t.Unidade,
		},
		Mes:       mes.Format("2006-01"),
		Dias:      []diaCalendarioJSON{},
		Bloqueado: bloqueado,
	}
	if metaDoMes != nil {
		resposta.Meta = &metaCalendarioJSON{
			Tipo:       metaDoMes.Tipo,
			Percentual: metas.PercentualDoMes(calculo, *metaDoMes, registros, mes, hoje),
		}
	}
	for dia := metas.InicioDoMes(mes); !dia.After(metas.FimDoMes(mes)); dia = metas.ProximoDia(dia) {
		chave := metas.FormatarData(dia)
		valor, marcado := registros[chave]
		item := diaCalendarioJSON{
			Data:     chave,
			Estado:   metas.EstadoDia(calculo, metaDoMes, registros, dia, hoje),
			Marcado:  marcado,
			Clicavel: !dia.After(hoje) && !bloqueado,
		}
		if marcado && t.Registro == metas.RegistroQuantidade {
			v := valor
			item.Valor = &v
		}
		resposta.Dias = append(resposta.Dias, item)
	}
	responder(w, http.StatusOK, resposta)
}
