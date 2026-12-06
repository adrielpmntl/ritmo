package tarefas

import (
	"time"

	"ritmo/internal/metas"
)

type metaBanco struct {
	ID int64
	metas.Meta
}

type tarefaBanco struct {
	ID          int64
	Nome        string
	Tipo        string
	Registro    string
	Unidade     string
	Prazo       *time.Time
	ConcluidaEm *time.Time
	CriadaEm    time.Time
	Versoes     []metas.VersaoDias
	Metas       []metaBanco
}

func (t *tarefaBanco) calculo() metas.Tarefa {
	return metas.Tarefa{
		Tipo:        t.Tipo,
		Registro:    t.Registro,
		CriadaEm:    t.CriadaEm,
		Prazo:       t.Prazo,
		ConcluidaEm: t.ConcluidaEm,
		Versoes:     t.Versoes,
	}
}

func (t *tarefaBanco) metaAtual() *metaBanco {
	for i := range t.Metas {
		if t.Metas[i].VigenteAte == nil {
			return &t.Metas[i]
		}
	}
	return nil
}

func (t *tarefaBanco) todasAsMetas() []metas.Meta {
	lista := make([]metas.Meta, len(t.Metas))
	for i, m := range t.Metas {
		lista[i] = m.Meta
	}
	return lista
}

func (t *tarefaBanco) atrasada(hoje time.Time) bool {
	return t.Tipo == metas.TipoUnica && t.ConcluidaEm == nil && t.Prazo != nil && t.Prazo.Before(hoje)
}

func (t *tarefaBanco) bloqueada(hoje time.Time) bool {
	return t.Tipo == metas.TipoUnica && (t.ConcluidaEm != nil || t.atrasada(hoje))
}

type metaJSON struct {
	Tipo         string  `json:"tipo"`
	Valor        float64 `json:"valor"`
	ValorInicial float64 `json:"valorInicial"`
	DataInicial  *string `json:"dataInicial"`
	DataFinal    *string `json:"dataFinal"`
}

type tarefaJSON struct {
	ID          int64     `json:"id"`
	Nome        string    `json:"nome"`
	Tipo        string    `json:"tipo"`
	Registro    string    `json:"registro"`
	Unidade     string    `json:"unidade"`
	Prazo       *string   `json:"prazo"`
	ConcluidaEm *string   `json:"concluidaEm"`
	CriadaEm    string    `json:"criadaEm"`
	Dias        []int     `json:"dias"`
	Meta        *metaJSON `json:"meta"`
	Atrasada    bool      `json:"atrasada"`
}

type itemHojeJSON struct {
	ID                 int64   `json:"id"`
	Nome               string  `json:"nome"`
	Tipo               string  `json:"tipo"`
	Registro           string  `json:"registro"`
	Unidade            string  `json:"unidade"`
	Prazo              *string `json:"prazo"`
	Concluida          bool    `json:"concluida"`
	FeitoHoje          bool    `json:"feitoHoje"`
	TotalHoje          float64 `json:"totalHoje"`
	TemLancamentosHoje bool    `json:"temLancamentosHoje"`
}

type hojeJSON struct {
	Tarefas   []itemHojeJSON `json:"tarefas"`
	Outras    []itemHojeJSON `json:"outras"`
	Atrasadas int            `json:"atrasadas"`
}

type atrasadaJSON struct {
	ID    int64  `json:"id"`
	Nome  string `json:"nome"`
	Prazo string `json:"prazo"`
}

type lancamentoJSON struct {
	ID    int64   `json:"id"`
	Valor float64 `json:"valor"`
}

type entradaTarefa struct {
	Nome     string    `json:"nome"`
	Tipo     string    `json:"tipo"`
	Registro string    `json:"registro"`
	Unidade  string    `json:"unidade"`
	Dias     []int     `json:"dias"`
	Prazo    *string   `json:"prazo"`
	Meta     *metaJSON `json:"meta"`
}

type entradaPrazo struct {
	Prazo string `json:"prazo"`
}

type entradaRegistro struct {
	Dia   string  `json:"dia"`
	Valor float64 `json:"valor"`
}

func textoData(data *time.Time) *string {
	if data == nil {
		return nil
	}
	texto := metas.FormatarData(*data)
	return &texto
}

func paraMetaJSON(m *metaBanco) *metaJSON {
	if m == nil {
		return nil
	}
	return &metaJSON{
		Tipo:         m.Tipo,
		Valor:        m.Valor,
		ValorInicial: m.ValorInicial,
		DataInicial:  textoData(m.DataInicial),
		DataFinal:    textoData(m.DataFinal),
	}
}

func paraTarefaJSON(t *tarefaBanco, hoje time.Time) tarefaJSON {
	dias := []int{}
	if t.Tipo == metas.TipoDiasFixos {
		dias = append(dias, metas.DiasEm(t.Versoes, hoje)...)
	}
	return tarefaJSON{
		ID:          t.ID,
		Nome:        t.Nome,
		Tipo:        t.Tipo,
		Registro:    t.Registro,
		Unidade:     t.Unidade,
		Prazo:       textoData(t.Prazo),
		ConcluidaEm: textoData(t.ConcluidaEm),
		CriadaEm:    metas.FormatarData(t.CriadaEm),
		Dias:        dias,
		Meta:        paraMetaJSON(t.metaAtual()),
		Atrasada:    t.atrasada(hoje),
	}
}
